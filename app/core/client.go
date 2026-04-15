// Package core .
package core

import (
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/go-resty/resty/v2"
)

// CozeAPIClient Coze API客户端
type CozeAPIClient struct {
	Client     *resty.Client
	BaseURL    string
	APIKey     string
	sessionKey string       // 保存的 session_key
	sessionMu  sync.RWMutex // 保护 sessionKey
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
