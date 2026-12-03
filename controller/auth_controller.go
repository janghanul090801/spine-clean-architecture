package controller

import (
	"github.com/NARUBROWN/spine/pkg/api"
	"github.com/NARUBROWN/spine/pkg/httpx"
	"github.com/NARUBROWN/spine/pkg/input"
	"github.com/NARUBROWN/spine/pkg/spine"
	"github.com/janghanul090801/spine-clean-architecture/domain"
)

type AuthController struct {
	authService domain.AuthUseCase
}

func (*AuthController) Constructor(authService domain.AuthUseCase) *AuthController {
	return &AuthController{
		authService: authService,
	}
}

func (c *AuthController) RegisterRoutes(r *api.Registry) {
	r.POST("/login", c.Login)
	r.GET("/refresh_token", c.RefreshToken)
	r.POST("/signup", c.Signup)
}

func (c *AuthController) Login(ctx spine.Ctx, body input.Body[domain.LoginRequest]) (httpx.Response[domain.AuthResponse], error) {
	user, err := c.authService.Login(ctx.ExecutionContext().Context(), body.Email, body.Password)
	if err != nil {
		return httpx.Response[domain.AuthResponse]{}, respondError(err)
	}

	return c.issueTokens(ctx, user)
}

func (c *AuthController) RefreshToken(ctx spine.Ctx, body input.Body[domain.RefreshTokenRequest]) (httpx.Response[domain.AuthResponse], error) {
	user, err := c.authService.ExtractUserFromRefreshToken(ctx.ExecutionContext().Context(), body.RefreshToken)
	if err != nil {
		return httpx.Response[domain.AuthResponse]{}, respondError(err)
	}

	return c.issueTokens(ctx, user)
}

func (c *AuthController) Signup(ctx spine.Ctx, body input.Body[domain.SignupRequest]) (httpx.Response[domain.AuthResponse], error) {
	user, err := c.authService.Register(ctx.ExecutionContext().Context(), body.Name, body.Email, body.Password)
	if err != nil {
		return httpx.Response[domain.AuthResponse]{}, respondError(err)
	}

	return c.issueTokens(ctx, user)
}

func (c *AuthController) issueTokens(ctx spine.Ctx, user *domain.User) (httpx.Response[domain.AuthResponse], error) {
	accessToken, refreshToken, err := c.authService.CreateAccessAndRefreshToken(ctx.ExecutionContext().Context(), user)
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
