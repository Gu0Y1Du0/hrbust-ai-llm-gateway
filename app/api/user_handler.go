package api

import (
	"context"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
	"hrbust.edu.cn/hrbust-ai-llm-gateway/app/service"
)

type UserHandler struct {
	userSvc *service.UserService
}

func NewUserHandler(userSvc *service.UserService) *UserHandler {
	return &UserHandler{userSvc: userSvc}
}

// Login 用户登录
// @router /api/passport/web/email/login/ [POST]
func (uh *UserHandler) Login(ctx context.Context, c *app.RequestContext) {
	var req service.LoginRequest
	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(consts.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	resp, err := uh.userSvc.Login(ctx, &req)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	c.JSON(consts.StatusOK, resp)
}

// Register 用户注册
// @router /api/passport/web/email/register/v2/ [POST]
func (uh *UserHandler) Register(ctx context.Context, c *app.RequestContext) {
	var req service.RegisterRequest
	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(consts.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	resp, err := uh.userSvc.Register(ctx, &req)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	c.JSON(consts.StatusOK, resp)
}

// Logout 用户登出
// @router /api/passport/web/logout/ [GET]
func (uh *UserHandler) Logout(ctx context.Context, c *app.RequestContext) {
	resp, err := uh.userSvc.Logout(ctx)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	c.JSON(consts.StatusOK, resp)
}

// GetAccountInfo 获取账户信息
// @router /api/passport/account/info/v2/ [POST]
func (uh *UserHandler) GetAccountInfo(ctx context.Context, c *app.RequestContext) {
	resp, err := uh.userSvc.GetAccountInfo(ctx)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	c.JSON(consts.StatusOK, resp)
}
