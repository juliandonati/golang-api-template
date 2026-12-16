package auth

import "github.com/golang-api-template/internal/user"

func mapRegisterDtoToEntity(dto *RegisterDto) *user.User {
	return &user.User{
		Username:     dto.Username,
		Email:        dto.Email,
		PasswordHash: dto.Password,
		Role:         user.ROLE_USER,
	}
}

func mapLoginDtoToEntity(dto *LoginDto) *user.User {
	return &user.User{
		Username:     dto.Username,
		PasswordHash: dto.Password,
	}
}
