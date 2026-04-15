// Package core .
package core

import (
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/go-resty/resty/v2"
)

// SessionExpiredHandler session 过期时的回调类型
type SessionExpiredHandler func() error

// CozeAPIClient Coze API客户端
type CozeAPIClient struct {
	Client                *resty.Client
	BaseURL               string
	LocalStorageBaseURL   string // local_storage 代理目标 URL
	APIKey                string
	sessionKey            string       // 保存的 session_key
	sessionMu             sync.RWMutex // 保护 sessionKey
	sessionExpiredHandler SessionExpiredHandler
}

// NewCozeAPIClient 创建新的Coze API客户端
func NewCozeAPIClient(baseURL, apiKey string) *CozeAPIClient {
	client := resty.New()

	// 配置HTTP传输层
	client.SetTransport(&http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 10,
		IdleConnTimeout:     90 * time.Second,
		TLSHandshakeTimeout: 10 * time.Second,
	})

	client.SetTimeout(60 * time.Second)
	client.SetRetryCount(3)
	client.SetRetryWaitTime(1 * time.Second)
	client.SetRetryMaxWaitTime(10 * time.Second)

	// 添加重试条件
	client.AddRetryCondition(func(r *resty.Response, err error) bool {
		return r.StatusCode() >= 500 || err != nil
	})

	return &CozeAPIClient{
		Client:  client,
		BaseURL: baseURL,
		APIKey:  apiKey,
	}
}

// SetLocalStorageBaseURL 设置 local_storage 代理目标 URL
func (c *CozeAPIClient) SetLocalStorageBaseURL(url string) {
	c.LocalStorageBaseURL = url
}

// SetSessionKey 保存 session_key
func (c *CozeAPIClient) SetSessionKey(sessionKey string) {
	c.sessionMu.Lock()
	c.sessionKey = sessionKey
	c.sessionMu.Unlock()
}

// GetSessionKey 获取 session_key
func (c *CozeAPIClient) GetSessionKey() string {
	c.sessionMu.RLock()
	defer c.sessionMu.RUnlock()
	return c.sessionKey
}

// SetSessionExpiredHandler 设置 session 过期回调
func (c *CozeAPIClient) SetSessionExpiredHandler(handler SessionExpiredHandler) {
	c.sessionExpiredHandler = handler
}

// IsSessionExpired 检测响应是否是 session 失效
func (c *CozeAPIClient) IsSessionExpired(resp *resty.Response) bool {
	if resp == nil {
		return false
	}
	body := string(resp.Body())
	return resp.StatusCode() == 200 &&
		(strings.Contains(body, "session not exist") ||
			strings.Contains(body, "700012006"))
}

// DoRequestWithSessionRetry 执行请求，如果 session 过期则自动重试
func (c *CozeAPIClient) DoRequestWithSessionRetry(requestFunc func() (*resty.Response, error)) (*resty.Response, error) {
	resp, err := requestFunc()
	if err != nil {
		return resp, err
	}

	if c.IsSessionExpired(resp) && c.sessionExpiredHandler != nil {
		log.Printf("[CozeAPIClient] Session expired, calling handler to re-login...")
		if reErr := c.sessionExpiredHandler(); reErr != nil {
			return resp, fmt.Errorf("session refresh failed: %w", reErr)
		}
		log.Printf("[CozeAPIClient] Session refreshed, retrying request...")
		// 重新执行请求
		return requestFunc()
	}

	return resp, nil
}

// SetAuthHeaders 设置认证头
func (c *CozeAPIClient) SetAuthHeaders(req *resty.Request) {
	req.SetHeader("Authorization", fmt.Sprintf("Bearer %s", c.APIKey))
	req.SetHeader("Content-Type", "application/json")
}

// SetAuthHeadersWithCookie 设置认证头并携带 session_key cookie
// 自动使用保存的 session_key
func (c *CozeAPIClient) SetAuthHeadersWithCookie(req *resty.Request) {
	req.SetHeader("Authorization", fmt.Sprintf("Bearer %s", c.APIKey))
	req.SetHeader("Content-Type", "application/json")
	sessionKey := c.GetSessionKey()
	if sessionKey != "" {
		req.SetCookie(&http.Cookie{Name: "session_key", Value: sessionKey})
	}
}

// SetAuthCookieOnly 仅使用 session_key cookie 认证，不添加 Authorization 头
// 用于用户态接口（如 knowledge 相关接口），自动使用保存的 session_key
func (c *CozeAPIClient) SetAuthCookieOnly(req *resty.Request) {
	req.SetHeader("Content-Type", "application/json")
	sessionKey := c.GetSessionKey()
	if sessionKey != "" {
		req.SetCookie(&http.Cookie{Name: "session_key", Value: sessionKey})
	}
}

// HandleAPIError 通用错误处理
func HandleAPIError(resp *resty.Response, err error) error {
	if err != nil {
		return err
	}

	if resp.StatusCode() >= 400 {
		return fmt.Errorf("API error: status=%d, body=%s", resp.StatusCode(), string(resp.Body()))
	}

	// 检查响应体中的错误码
	var apiResp struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}

	if err := resp.Result(); err == nil {
		if apiResp.Code != 0 { // 假设0表示成功
			return fmt.Errorf("API business error: code=%d, message=%s", apiResp.Code, apiResp.Message)
		}
	}

	return nil
}
