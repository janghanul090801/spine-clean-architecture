package controller

import (
	"github.com/NARUBROWN/spine/pkg/api"
	"github.com/NARUBROWN/spine/pkg/httpx"
	"github.com/NARUBROWN/spine/pkg/input"
	spinectx "github.com/NARUBROWN/spine/pkg/spine"
	"github.com/janghanul090801/spine-clean-architecture/domain"
)

type AuthController struct {
	service domain.AuthUseCase
}

func (*AuthController) Constructor(service domain.AuthUseCase) *AuthController {
	return &AuthController{
		service: service,
	}
}

func (c *AuthController) RegisterRoutes(r *api.Registry) {
	r.POST("/login", c.Login)
	r.GET("/refresh_token", c.RefreshToken)
	r.POST("/signup", c.Signup)
}

func (c *AuthController) Login(ctx spinectx.Ctx, body input.Body[domain.LoginRequest]) (httpx.Response[domain.AuthResponse], error) {
	user, err := c.service.Login(ctx.ExecutionContext().Context(), body.Email, body.Password)
	if err != nil {
		return httpx.Response[domain.AuthResponse]{}, respondError(err)
	}

	return c.issueTokens(ctx, user)
}

func (c *AuthController) RefreshToken(ctx spinectx.Ctx, body input.Body[domain.RefreshTokenRequest]) (httpx.Response[domain.AuthResponse], error) {
	user, err := c.service.ExtractUserFromRefreshToken(ctx.ExecutionContext().Context(), body.RefreshToken)
	if err != nil {
		return httpx.Response[domain.AuthResponse]{}, respondError(err)
	}

	return c.issueTokens(ctx, user)
}

func (c *AuthController) Signup(ctx spinectx.Ctx, body input.Body[domain.SignupRequest]) (httpx.Response[domain.AuthResponse], error) {
	user, err := c.service.Register(ctx.ExecutionContext().Context(), body.Name, body.Email, body.Password)
	if err != nil {
		return httpx.Response[domain.AuthResponse]{}, respondError(err)
	}

	return c.issueTokens(ctx, user)
}

func (c *AuthController) issueTokens(ctx spinectx.Ctx, user *domain.User) (httpx.Response[domain.AuthResponse], error) {
	accessToken, refreshToken, err := c.service.CreateAccessAndRefreshToken(ctx.ExecutionContext().Context(), user)
	if err != nil {
		return httpx.Response[domain.AuthResponse]{}, respondError(err)
	}

	response := domain.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}

	return httpx.Response[domain.AuthResponse]{
		Body: response,
	}, nil
}
