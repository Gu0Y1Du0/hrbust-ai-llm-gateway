package service

import (
	"context"
	"fmt"
	"log"

	"hrbust.edu.cn/hrbust-ai-llm-gateway/app/core"
)

// UserService 用户态服务
type UserService struct {
	client *core.CozeAPIClient
}

// NewUserService 创建用户服务实例
func NewUserService(client *core.CozeAPIClient) *UserService {
	return &UserService{
		client: client,
	}
}

// LoginRequest 登录请求
type LoginRequest struct {
	Email    string `json:"email" form:"email"`
	Password string `json:"password" form:"password"`
}

// RegisterRequest 注册请求
type RegisterRequest struct {
	Email    string `json:"email" form:"email"`
	Password string `json:"password" form:"password"`
}

// UserInfo 用户信息
type UserInfo struct {
	UserID       int64  `json:"user_id,string,omitempty"`
	Name         string `json:"name,omitempty"`
	Email        string `json:"email,omitempty"`
	IconURL      string `json:"icon_url,omitempty"`
	UserUniqueName string `json:"user_unique_name,omitempty"`
	Description  string `json:"description,omitempty"`
}

// LoginResponse 登录响应
type LoginResponse struct {
	Data *UserInfo `json:"data,omitempty"`
	Code int64     `json:"code"`
	Msg  string    `json:"msg"`
}

// RegisterResponse 注册响应
type RegisterResponse struct {
	Data *UserInfo `json:"data,omitempty"`
	Code int64     `json:"code"`
	Msg  string    `json:"msg"`
}

// AccountInfoResponse 账户信息响应
type AccountInfoResponse struct {
	Data *UserInfo `json:"data,omitempty"`
	Code int64     `json:"code"`
	Msg  string    `json:"msg"`
}

// LogoutResponse 登出响应
type LogoutResponse struct {
	Code int64 `json:"code"`
	Msg  string `json:"msg"`
}

// Login 用户登录
// POST /passport/web/email/login/
func (us *UserService) Login(ctx context.Context, req *LoginRequest) (*LoginResponse, error) {
	var resp LoginResponse

	r := us.client.Client.R().
		SetContext(ctx).
		SetBody(req).
		SetResult(&resp)
	r.SetAuthToken(us.client.APIKey)

	httpResp, err := r.Post(us.client.BaseURL + "/api/passport/web/email/login/")
	if err != nil {
		return nil, fmt.Errorf("login failed: %w", err)
	}

	// 调试：输出响应 cookies
	log.Printf("[Login Debug] Response Status: %s", httpResp.Status())
	log.Printf("[Login Debug] Response Cookies: %v", httpResp.Cookies())
	for _, cookie := range httpResp.Cookies() {
		log.Printf("[Login Debug] Cookie - Name: %s, Value: %s, Path: %s, Domain: %s",
			cookie.Name, cookie.Value, cookie.Path, cookie.Domain)
	}

	return &resp, nil
}

// Register 用户注册
// POST /passport/web/email/register/v2/
func (us *UserService) Register(ctx context.Context, req *RegisterRequest) (*RegisterResponse, error) {
	var resp RegisterResponse

	r := us.client.Client.R().
		SetContext(ctx).
		SetBody(req).
		SetResult(&resp)
	r.SetAuthToken(us.client.APIKey)

	_, err := r.Post(us.client.BaseURL + "/api/passport/web/email/register/v2/")
	if err != nil {
		return nil, fmt.Errorf("register failed: %w", err)
	}

	return &resp, nil
}

// GetAccountInfo 获取账户信息
// POST /passport/account/info/v2/
func (us *UserService) GetAccountInfo(ctx context.Context) (*AccountInfoResponse, error) {
	var resp AccountInfoResponse

	r := us.client.Client.R().
		SetContext(ctx).
		SetBody(map[string]interface{}{}).
		SetResult(&resp)
	r.SetAuthToken(us.client.APIKey)

	_, err := r.Post(us.client.BaseURL + "/api/passport/account/info/v2/")
	if err != nil {
		return nil, fmt.Errorf("get account info failed: %w", err)
	}

	return &resp, nil
}

// Logout 用户登出
// GET /passport/web/logout/
func (us *UserService) Logout(ctx context.Context) (*LogoutResponse, error) {
	var resp LogoutResponse

	r := us.client.Client.R().
		SetContext(ctx).
		SetResult(&resp)
	r.SetAuthToken(us.client.APIKey)

	_, err := r.Get(us.client.BaseURL + "/api/passport/web/logout/")
	if err != nil {
		return nil, fmt.Errorf("logout failed: %w", err)
	}

	return &resp, nil
}
