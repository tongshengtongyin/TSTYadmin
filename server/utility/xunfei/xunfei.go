package xunfei

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

type AuthResult struct {
	Authorization string
	Date          string
	Host          string
	AppId         string
}

type TtsAuthResult struct {
	Authorization string
	Date          string
	Host          string
	AppId         string
	ServiceType   string
}

func getConfig(ctx context.Context, key string, defaultVal string) string {
	val, _ := g.DB().Ctx(ctx).Model("xy_sys_config").Where("config_key", key).Value("config_value")
	if val.IsEmpty() {
		return defaultVal
	}
	return val.String()
}

func generateAuth(host, path, apiKey, apiSecret string) (authorization, date string, err error) {
	date = time.Now().UTC().Format(time.RFC1123)
	signatureOrigin := fmt.Sprintf("host: %s\ndate: %s\nGET %s HTTP/1.1", host, date, path)
	mac := hmac.New(sha256.New, []byte(apiSecret))
	mac.Write([]byte(signatureOrigin))
	signature := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	authorizationOrigin := fmt.Sprintf(`api_key="%s", algorithm="hmac-sha256", headers="host date request-line", signature="%s"`, apiKey, signature)
	authorization = base64.StdEncoding.EncodeToString([]byte(authorizationOrigin))
	return
}

func GenerateIseAuth(ctx context.Context) (*AuthResult, error) {
	appId := getConfig(ctx, "xunfei_app_id", "")
	apiKey := getConfig(ctx, "xunfei_api_key", "")
	apiSecret := getConfig(ctx, "xunfei_api_secret", "")
	host := getConfig(ctx, "xunfei_ise_host", "ise-api.xfyun.cn")
	path := getConfig(ctx, "xunfei_ise_path", "/v2/open-ise")

	if appId == "" || apiKey == "" || apiSecret == "" {
		return nil, fmt.Errorf("讯飞配置缺失，请在管理后台或config.yaml中配置")
	}

	auth, date, err := generateAuth(host, path, apiKey, apiSecret)
	if err != nil {
		return nil, err
	}
	return &AuthResult{
		Authorization: auth,
		Date:          date,
		Host:          host,
		AppId:         appId,
	}, nil
}

func GenerateTtsAuth(ctx context.Context) (*TtsAuthResult, error) {
	appId := getConfig(ctx, "xunfei_app_id", "")
	apiKey := getConfig(ctx, "xunfei_api_key", "")
	apiSecret := getConfig(ctx, "xunfei_api_secret", "")
	host := getConfig(ctx, "xunfei_tts_host", "cbm01.cn-huabei-1.xf-yun.com")
	path := getConfig(ctx, "xunfei_tts_path", "/v1/private/mcd9m97e6")
	serviceType := getConfig(ctx, "xunfei_tts_service_type", "mcd9m97e6")

	if appId == "" || apiKey == "" || apiSecret == "" {
		return nil, fmt.Errorf("讯飞配置缺失，请在管理后台或config.yaml中配置")
	}

	auth, date, err := generateAuth(host, path, apiKey, apiSecret)
	if err != nil {
		return nil, err
	}
	return &TtsAuthResult{
		Authorization: auth,
		Date:          date,
		Host:          host,
		AppId:         appId,
		ServiceType:   serviceType,
	}, nil
}
