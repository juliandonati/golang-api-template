package user

import "time"

type RegisterDto struct {
	Username string
	Email    string
	Password string
}

type CreatedUserDto struct {
	Id        uint64
	Username  string
	Email     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type UserPublicInfoDto struct {
	Id       uint64
	Username string
}

type LoginDto struct {
	Username string
	Password string
}
