package auth

import (
	"github.com/golang-api-template/internal/role"
	"github.com/golang-api-template/internal/securityx"
	"github.com/golang-api-template/internal/user"
)

func mapRegisterDtoToEntity(dto *securityx.RegisterDto) *user.User {
	return &user.User{
		Username: dto.Username,
		Email:    dto.Email,
		Password: dto.Password,
		Role:     role.ROLE_USER,
	}
}

func mapLoginDtoToEntity(dto *securityx.LoginDto) *user.User {
	return &user.User{
		Username: dto.Username,
		Password: dto.Password,
	}
}
