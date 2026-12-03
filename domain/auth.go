package domain

import "context"

type LoginRequest struct {
	Email    string `form:"email" json:"email" binding:"required,email" validate:"required,email"`
	Password string `form:"password" json:"password" binding:"required" validate:"required"`
}

type RefreshTokenRequest struct {
	RefreshToken string `form:"refreshToken" json:"refreshToken" binding:"required" validate:"required"`
}

type SignupRequest struct {
	Name     string `form:"name" json:"name" binding:"required" validate:"required"`
	Email    string `form:"email" json:"email" binding:"required,email" validate:"required,email"`
	Password string `form:"password" json:"password" binding:"required" validate:"required"`
}

type AuthResponse struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
}

type AuthUseCase interface {
	Register(c context.Context, name, email, password string) (*User, error)
	Login(c context.Context, email, password string) (*User, error)
	CreateAccessAndRefreshToken(c context.Context, user *User) (string, string, error)
	ExtractUserFromRefreshToken(c context.Context, requestToken string) (*User, error)
}
