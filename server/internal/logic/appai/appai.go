package appai

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"

	api "xygo/api/app"
	"xygo/internal/consts"
	"xygo/internal/library/contexts"
	"xygo/internal/model/entity"
	"xygo/internal/dao"
	"xygo/internal/service"
	"xygo/utility/volcrtc"
)

const (
	rtcExpireSeconds = int64(3600)
)

type sAppAi struct{}

func init() {
	service.RegisterAppAi(New())
}

func New() *sAppAi {
	return &sAppAi{}
}

func getConfig(ctx context.Context, key string, defaultVal string) string {
	val, _ := g.DB().Ctx(ctx).Model("xy_sys_config").Where("config_key", key).Value("config_value")
	if val.IsEmpty() {
		return defaultVal
	}
	return val.String()
}

func getChildId(ctx context.Context) uint64 {
	childId := contexts.GetDataUint64(ctx, "appChildId")
	if childId > 0 {
		return childId
	}
	parentId := contexts.GetDataUint64(ctx, "appParentId")
	if parentId > 0 {
		var parent *entity.Parent
		_ = dao.Parent.Ctx(ctx).Where("id", parentId).Scan(&parent)
		if parent != nil {
			return parent.ChildId
		}
	}
	return 0
}

func (s *sAppAi) GenerateRtcToken(ctx context.Context, roomId string) (*api.RtcTokenRes, error) {
	childId := getChildId(ctx)
	if childId == 0 {
		return nil, gerror.NewCode(consts.CodeNotAuthorized, "无法确定幼儿身份")
	}

	appId := getConfig(ctx, "volc_rtc_app_id", "")
	appKey := getConfig(ctx, "volc_rtc_app_key", "")
	if appId == "" || appKey == "" {
		return nil, gerror.NewCode(consts.CodeExternalServiceError, "RTC配置缺失")
	}

	if roomId == "" {
		roomId = volcrtc.GetRoomID()
	}

	userId := gconv.String(childId)

	token, err := volcrtc.GenerateToken(appId, appKey, roomId, userId, rtcExpireSeconds)
	if err != nil {
		g.Log().Errorf(ctx, "RTC Token生成失败: %v", err)
		return nil, gerror.NewCode(consts.CodeExternalServiceError, "RTC Token生成失败")
	}

	return &api.RtcTokenRes{
		AppId:         appId,
		RoomId:        roomId,
		UserId:        userId,
		Token:         token,
		ExpireSeconds: rtcExpireSeconds,
	}, nil
}

func (s *sAppAi) StartVoiceChat(ctx context.Context, req *api.StartVoiceChatReq) (*api.StartVoiceChatRes, error) {
	childId := getChildId(ctx)
	if childId == 0 {
		return nil, gerror.NewCode(consts.CodeNotAuthorized, "无法确定幼儿身份")
	}

	character := GetCharacter(req.CharacterId)
	if character == nil {
		return &api.StartVoiceChatRes{
			Success:      false,
			ErrorMessage: "无效的角色ID",
		}, nil
	}

	var scenePrompt, sceneName, welcomeMessage string
	if req.SceneId != "" {
		scene := GetScene(req.SceneId)
		if scene != nil {
			scenePrompt = scene.ScenePrompt
			sceneName = scene.SceneName
			if req.CharacterId == "ayimo" {
				welcomeMessage = scene.AyimoWelcome
			} else {
				welcomeMessage = scene.AniureWelcome
			}
		}
	}
	if welcomeMessage == "" {
		if req.CharacterId == "ayimo" {
			welcomeMessage = "你好呀，小朋友！我是阿依莫，我们开始聊天吧！"
		} else {
			welcomeMessage = "嗨，小朋友！我是阿牛惹，我们开始聊天吧！"
		}
	}

	systemPrompt := BuildSystemPrompt(req.CharacterId, scenePrompt)

	appId := getConfig(ctx, "volc_rtc_app_id", "")
	asrAppId := getConfig(ctx, "volc_asr_app_id", appId)
	llmEndpointId := getConfig(ctx, "volc_llm_endpoint_id", "")
	ttsAppId := getConfig(ctx, "volc_tts_app_id", appId)
	volcHost := getConfig(ctx, "volc_rtc_api_host", "rtc.volcengineapi.com")
	startChatPath := getConfig(ctx, "volc_rtc_start_chat_path", "/api/v1/rtc/voicechat/start")

	requestBody := map[string]interface{}{
		"AppId":      appId,
		"RoomId":     req.RoomId,
		"TaskId":     req.TaskId,
		"BotUserId":  character.BotUserId,
		"ASRConfig": map[string]interface{}{
			"AppId": asrAppId,
		},
		"LLMConfig": map[string]interface{}{
			"AppId":        llmEndpointId,
			"SystemPrompt": systemPrompt,
		},
		"TTSConfig": map[string]interface{}{
			"AppId":      ttsAppId,
			"VoiceType":  character.TtsVoiceType,
			"Cluster":    character.TtsCluster,
		},
	}

	bodyBytes, err := json.Marshal(requestBody)
	if err != nil {
		return &api.StartVoiceChatRes{
			Success:      false,
			ErrorMessage: "请求构建失败",
		}, nil
	}

	signer := volcrtc.NewApiSigner(ctx)
	statusCode, respBody, err := signer.DoRequestWithBody(ctx, "POST", volcHost, startChatPath, "", bodyBytes)
	if err != nil {
		g.Log().Errorf(ctx, "火山引擎StartVoiceChat调用失败: %v", err)
		return &api.StartVoiceChatRes{
			Success:      false,
			ErrorMessage: "语音对话服务调用失败",
		}, nil
	}

	if statusCode != http.StatusOK {
		g.Log().Errorf(ctx, "火山引擎StartVoiceChat返回错误: status=%d, body=%s", statusCode, string(respBody))
		return &api.StartVoiceChatRes{
			Success:      false,
			ErrorMessage: fmt.Sprintf("语音对话服务返回错误(%d)", statusCode),
		}, nil
	}

	var volcResp map[string]interface{}
	if err := json.Unmarshal(respBody, &volcResp); err != nil {
		return &api.StartVoiceChatRes{
			Success:      false,
			ErrorMessage: "语音对话服务响应解析失败",
		}, nil
	}

	respData, _ := volcResp["Data"].(map[string]interface{})
	if respData == nil {
		respData = volcResp
	}

	asrConfig, _ := json.Marshal(respData["ASRConfig"])
	llmConfig, _ := json.Marshal(respData["LLMConfig"])
	ttsConfig, _ := json.Marshal(respData["TTSConfig"])

	return &api.StartVoiceChatRes{
		Success:        true,
		TaskId:         req.TaskId,
		RoomId:         req.RoomId,
		BotUserId:      character.BotUserId,
		WelcomeMessage: welcomeMessage,
		AsrConfig:      string(asrConfig),
		LlmConfig:      string(llmConfig),
		TtsConfig:      string(ttsConfig),
		SceneId:        req.SceneId,
		SceneName:      sceneName,
		ScenePrompt:    scenePrompt,
	}, nil
}

func (s *sAppAi) StopVoiceChat(ctx context.Context, req *api.StopVoiceChatReq) (*api.StopVoiceChatRes, error) {
	appId := getConfig(ctx, "volc_rtc_app_id", "")
	volcHost := getConfig(ctx, "volc_rtc_api_host", "rtc.volcengineapi.com")
	stopChatPath := getConfig(ctx, "volc_rtc_stop_chat_path", "/api/v1/rtc/voicechat/stop")

	requestBody := map[string]interface{}{
		"AppId":  appId,
		"RoomId": req.RoomId,
		"TaskId": req.TaskId,
	}

	bodyBytes, err := json.Marshal(requestBody)
	if err != nil {
		return &api.StopVoiceChatRes{
			Success:      false,
			ErrorMessage: "请求构建失败",
		}, nil
	}

	signer := volcrtc.NewApiSigner(ctx)
	statusCode, respBody, err := signer.DoRequestWithBody(ctx, "POST", volcHost, stopChatPath, "", bodyBytes)
	if err != nil {
		g.Log().Errorf(ctx, "火山引擎StopVoiceChat调用失败: %v", err)
		return &api.StopVoiceChatRes{
			Success:      false,
			ErrorMessage: "语音对话服务调用失败",
		}, nil
	}

	if statusCode != http.StatusOK {
		g.Log().Errorf(ctx, "火山引擎StopVoiceChat返回错误: status=%d, body=%s", statusCode, string(respBody))
		return &api.StopVoiceChatRes{
			Success:      false,
			ErrorMessage: fmt.Sprintf("语音对话服务返回错误(%d)", statusCode),
		}, nil
	}

	return &api.StopVoiceChatRes{
		Success: true,
		TaskId:  req.TaskId,
		RoomId:  req.RoomId,
	}, nil
}

var _ = io.ReadAll
var _ = time.Now
