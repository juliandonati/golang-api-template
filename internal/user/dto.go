package user

import "time"

type CreateUserDTO struct {
	Username string `json:"username" binding:"required,min=3,max=15"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,safe_password"`
	Role     string `json:"role" binding:"required"`
}

type CreatedUserDTO struct {
	ID        uint64    `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

type UpdatePasswordDTO struct {
	Password string `json:"password" binding:"required,safe_password"`
}
type UpdateEmailDTO struct {
	Email string `json:"email" binding:"required,email"`
}
type UpdateUsernameDTO struct {
	Username string `json:"username" binding:"required,min=3,max=15"`
}
type UpdateRoleDTO struct {
	Role string `json:"role" binding:"required,oneof=ROLE_USER ROLE_ADMIN"`
}

type UserPublicInfoDTO struct {
	ID       uint64 `json:"id"`
	Username string `json:"username"`
}

type UserPrivateInfoDTO struct {
	ID        uint64    `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	State     string    `json:"state"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
