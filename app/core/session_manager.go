// Package core .
package core

import (
	"fmt"
	"log"
	"time"
)

// SessionManager 会话管理器，负责自动登录和 session_key 刷新
type SessionManager struct {
	client     *CozeAPIClient
	authConfig AuthConfig
	stopCh     chan struct{}
}

// NewSessionManager 创建会话管理器
func NewSessionManager(client *CozeAPIClient, authConfig AuthConfig) *SessionManager {
	return &SessionManager{
		client:     client,
		authConfig: authConfig,
		stopCh:     make(chan struct{}),
	}
}

// Start 启动会话管理器：立即登录并启动定时刷新
func (sm *SessionManager) Start() error {
	// 立即执行一次登录
	if err := sm.login(); err != nil {
		return fmt.Errorf("initial login failed: %w", err)
	}

	// 启动定时刷新 goroutine（每 30 分钟刷新一次）
	go sm.startRefreshLoop()

	log.Printf("[SessionManager] Started, session_key refreshed every 30 minutes")
	return nil
}

// Stop 停止会话管理器
func (sm *SessionManager) Stop() {
	close(sm.stopCh)
}

// login 执行登录并保存 session_key
func (sm *SessionManager) login() error {
	reqBody := map[string]string{
		"email":    sm.authConfig.Username,
		"password": sm.authConfig.Password,
	}

	var resp struct {
		Code int    `json:"code"`
		Msg  string `json:"msg"`
		Data *struct {
			SessionKey string `json:"session_key"`
		} `json:"data"`
	}

	r := sm.client.Client.R().
		SetBody(reqBody).
		SetResult(&resp)
	r.SetAuthToken(sm.client.APIKey)

	httpResp, err := r.Post(sm.client.BaseURL + "/api/passport/web/email/login/")
	if err != nil {
		return fmt.Errorf("login request failed: %w", err)
	}

	log.Printf("[SessionManager] Login response status: %s", httpResp.Status())
	log.Printf("[SessionManager] Login response cookies: %v", httpResp.Cookies())

	if resp.Code != 0 {
		return fmt.Errorf("login failed: code=%d, msg=%s", resp.Code, resp.Msg)
	}

	// Try to get session_key from JSON response first
	if resp.Data != nil && resp.Data.SessionKey != "" {
		sm.client.SetSessionKey(resp.Data.SessionKey)
		log.Printf("[SessionManager] Login successful, session_key from JSON")
		return nil
	}

	// Fallback: check for session_key in response cookies
	for _, cookie := range httpResp.Cookies() {
		if cookie.Name == "session_key" && cookie.Value != "" {
			sm.client.SetSessionKey(cookie.Value)
			log.Printf("[SessionManager] Login successful, session_key from cookie")
			return nil
		}
	}

	return fmt.Errorf("login response missing session_key")
}

// startRefreshLoop 定时刷新 session_key
func (sm *SessionManager) startRefreshLoop() {
	// 每 30 分钟刷新一次
	ticker := time.NewTicker(30 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := sm.login(); err != nil {
				log.Printf("[SessionManager] Refresh failed: %v", err)
			}
		case <-sm.stopCh:
			log.Printf("[SessionManager] Stopping refresh loop")
			return
		}
	}
}
