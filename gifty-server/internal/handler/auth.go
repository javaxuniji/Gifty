package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/yujianfx/gifty-server/internal/pkg/errcode"
	"github.com/yujianfx/gifty-server/internal/pkg/response"
	"github.com/yujianfx/gifty-server/internal/service"
)

type AuthHandler struct {
	authSvc *service.AuthService
}

func NewAuthHandler(authSvc *service.AuthService) *AuthHandler {
	return &AuthHandler{authSvc: authSvc}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req service.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, errcode.ErrInvalidParam, err.Error())
		return
	}

	res, err := h.authSvc.Register(&req)
	if err == service.ErrUserExists {
		response.Fail(c, 400, errcode.ErrUserExists, err.Error())
		return
	}
	if err != nil {
		response.Fail(c, 500, errcode.ErrInternal, "注册失败")
		return
	}

	response.Success(c, res)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req service.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, errcode.ErrInvalidParam, err.Error())
		return
	}

	res, err := h.authSvc.Login(&req)
	if err == service.ErrInvalidCredentials {
		response.Fail(c, 401, errcode.ErrInvalidPassword, err.Error())
		return
	}
	if err != nil {
		response.Fail(c, 500, errcode.ErrInternal, "登录失败")
		return
	}

	response.Success(c, res)
}
