package volcrtc

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

const (
	algorithm = "HMAC-SHA256"
	service   = "rtc"
	region    = "cn-north-1"
)

type ApiSigner struct {
	accessKeyID string
	secretKey   string
}

func NewApiSigner(ctx context.Context) *ApiSigner {
	accessKeyID := getConfig(ctx, "volc_access_key_id", "")
	secretKey := getConfig(ctx, "volc_secret_key", "")
	return &ApiSigner{
		accessKeyID: accessKeyID,
		secretKey:   secretKey,
	}
}

func getConfig(ctx context.Context, key string, defaultVal string) string {
	val, _ := g.DB().Ctx(ctx).Model("xy_sys_config").Where("config_key", key).Value("config_value")
	if val.IsEmpty() {
		return defaultVal
	}
	return val.String()
}

func hmacSHA256(key []byte, data []byte) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write(data)
	return mac.Sum(nil)
}

func hmacSHA256Hex(key []byte, data []byte) string {
	return hex.EncodeToString(hmacSHA256(key, data))
}

func sha256Hex(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

func (s *ApiSigner) Sign(ctx context.Context, method, host, path string, queryString string, body []byte, contentType string) (map[string]string, error) {
	now := time.Now().UTC()
	xDate := now.Format("20060102T150405Z")
	shortDate := now.Format("20060102")

	contentSha256 := sha256Hex(body)

	headers := map[string]string{
		"Host":             host,
		"Content-Type":     contentType,
		"x-Date":           xDate,
		"x-Content-Sha256": contentSha256,
	}

	signedHeadersList := []string{"content-type", "host", "x-content-sha256", "x-date"}
	sort.Strings(signedHeadersList)

	var canonicalHeadersBuf bytes.Buffer
	for _, h := range signedHeadersList {
		val := headers[strings.Title(h)]
		if val == "" {
			val = getHeaderCI(headers, h)
		}
		canonicalHeadersBuf.WriteString(h)
		canonicalHeadersBuf.WriteString(":")
		canonicalHeadersBuf.WriteString(val)
		canonicalHeadersBuf.WriteString("\n")
	}
	canonicalHeaders := canonicalHeadersBuf.String()
	signedHeaders := strings.Join(signedHeadersList, ";")

	canonicalRequest := fmt.Sprintf("%s\n%s\n%s\n%s\n%s\n%s",
		strings.ToUpper(method),
		path,
		canonicalQueryString(queryString),
		canonicalHeaders,
		signedHeaders,
		contentSha256,
	)

	stringToSign := fmt.Sprintf("%s\n%s\n%s/%s/%s/request\n%s",
		algorithm,
		xDate,
		shortDate,
		region,
		service,
		sha256Hex([]byte(canonicalRequest)),
	)

	kDate := hmacSHA256([]byte(s.secretKey), []byte(shortDate))
	kRegion := hmacSHA256(kDate, []byte(region))
	kService := hmacSHA256(kRegion, []byte(service))
	kSigning := hmacSHA256(kService, []byte("request"))

	signature := hex.EncodeToString(hmacSHA256(kSigning, []byte(stringToSign)))

	authorization := fmt.Sprintf("%s Credential=%s/%s/%s/%s/request, SignedHeaders=%s, Signature=%s",
		algorithm,
		s.accessKeyID,
		shortDate,
		region,
		service,
		signedHeaders,
		signature,
	)

	result := map[string]string{
		"Authorization":    authorization,
		"Content-Type":     contentType,
		"x-Date":           xDate,
		"x-Content-Sha256": contentSha256,
		"Host":             host,
	}
	return result, nil
}

func getHeaderCI(headers map[string]string, key string) string {
	lk := strings.ToLower(key)
	for k, v := range headers {
		if strings.ToLower(k) == lk {
			return v
		}
	}
	return ""
}

func canonicalQueryString(qs string) string {
	if qs == "" {
		return ""
	}
	params := strings.Split(qs, "&")
	type kv struct {
		k, v string
	}
	var pairs []kv
	for _, p := range params {
		idx := strings.Index(p, "=")
		if idx > 0 {
			pairs = append(pairs, kv{p[:idx], p[idx+1:]})
		} else {
			pairs = append(pairs, kv{p, ""})
		}
	}
	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i].k < pairs[j].k
	})
	var buf bytes.Buffer
	for i, p := range pairs {
		if i > 0 {
			buf.WriteString("&")
		}
		buf.WriteString(urlEscape(p.k))
		buf.WriteString("=")
		buf.WriteString(urlEscape(p.v))
	}
	return buf.String()
}

func urlEscape(s string) string {
	encoded := url.QueryEscape(s)
	encoded = strings.ReplaceAll(encoded, "+", "%20")
	encoded = strings.ReplaceAll(encoded, "*", "%2A")
	encoded = strings.ReplaceAll(encoded, "%7E", "~")
	return encoded
}

func (s *ApiSigner) DoRequest(ctx context.Context, method, host, path, queryString string, body []byte) (*http.Response, error) {
	contentType := "application/json"
	headers, err := s.Sign(ctx, method, host, path, queryString, body, contentType)
	if err != nil {
		return nil, err
	}

	urlStr := fmt.Sprintf("https://%s%s", host, path)
	if queryString != "" {
		urlStr += "?" + queryString
	}

	req, err := http.NewRequestWithContext(ctx, method, urlStr, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	client := &http.Client{Timeout: 30 * time.Second}
	return client.Do(req)
}

func (s *ApiSigner) DoRequestWithBody(ctx context.Context, method, host, path, queryString string, body []byte) (statusCode int, respBody []byte, err error) {
	resp, err := s.DoRequest(ctx, method, host, path, queryString, body)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	respBody, err = io.ReadAll(resp.Body)
	return resp.StatusCode, respBody, err
}
