package app

import "github.com/gogf/gf/v2/frame/g"

type RtcTokenReq struct {
	g.Meta  `path:"/api/v1/ai/rtc/token" method:"post" tags:"AppAi" summary:"Get RTC token"`
	RoomId  string `json:"roomId"`
}

type RtcTokenRes struct {
	AppId        string `json:"appId"`
	RoomId       string `json:"roomId"`
	UserId       string `json:"userId"`
	Token        string `json:"token"`
	ExpireSeconds int64 `json:"expireSeconds"`
}

type StartVoiceChatReq struct {
	g.Meta      `path:"/api/v1/ai/voicechat/start" method:"post" tags:"AppAi" summary:"Start voice chat"`
	RoomId      string `json:"roomId"`
	TaskId      string `json:"taskId"`
	CharacterId string `json:"characterId"`
	SceneId     string `json:"sceneId"`
}

type StartVoiceChatRes struct {
	Success        bool   `json:"success"`
	TaskId         string `json:"taskId"`
	RoomId         string `json:"roomId"`
	BotUserId      string `json:"botUserId"`
	WelcomeMessage string `json:"welcomeMessage"`
	AsrConfig      string `json:"asrConfig"`
	LlmConfig      string `json:"llmConfig"`
	TtsConfig      string `json:"ttsConfig"`
	SceneId        string `json:"sceneId"`
	SceneName      string `json:"sceneName"`
	ScenePrompt    string `json:"scenePrompt"`
	ErrorMessage   string `json:"errorMessage"`
}

type StopVoiceChatReq struct {
	g.Meta `path:"/api/v1/ai/voicechat/stop" method:"post" tags:"AppAi" summary:"Stop voice chat"`
	RoomId string `json:"roomId"`
	TaskId string `json:"taskId"`
}

type StopVoiceChatRes struct {
	Success      bool   `json:"success"`
	TaskId       string `json:"taskId"`
	RoomId       string `json:"roomId"`
	ErrorMessage string `json:"errorMessage"`
}
