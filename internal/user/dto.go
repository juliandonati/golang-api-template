package user

import "time"

type CreateUserDto struct {
	Username string `json:"username" binding:"required,min=3,max=15"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,safe_password"`
	Role     string `json:"role" binding:"required"`
}

type CreatedUserDto struct {
	ID        uint64    `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

type UpdatePasswordDto struct {
	Password string `json:"password" binding:"required,safe_password"`
}
type UpdateEmailDto struct {
	Email string `json:"email" binding:"required,email"`
}
type UpdateUsernameDto struct {
	Username string `json:"username" binding:"required,min=3,max=15"`
}
type UpdateRoleDto struct {
	Role string `json:"role" binding:"required,oneof=ROLE_USER ROLE_ADMIN"`
}

type UserPublicInfoDto struct {
	ID       uint64 `json:"id"`
	Username string `json:"username"`
}

type UserPrivateInfoDto struct {
	ID        uint64    `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
