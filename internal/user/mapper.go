package user

// No hay un tipo para el mapper, ya que son solo funciones sueltas que no requieren de ningún atributo guardado.
func mapCreateUserDtoToEntity(dto *CreateUserDto) *User {
	return &User{
		Username: dto.Username,
		Email:    dto.Email,
		Password: dto.Password,
		Role:     dto.Role,
	}
}

func MapEntityToCreatedUserDto(entity *User) *CreatedUserDto {
	return &CreatedUserDto{
		ID:        entity.ID,
		Username:  entity.Username,
		Email:     entity.Email,
		Role:      entity.Role,
		CreatedAt: entity.CreatedAt,
	}
}

func mapEntityToUserPublicInfoDto(entity *User) *UserPublicInfoDto {
	return &UserPublicInfoDto{
		ID:       entity.ID,
		Username: entity.Username,
	}
}

func mapEntityToUserPrivateInfoDto(entity *User) *UserPrivateInfoDto {
	return &UserPrivateInfoDto{
		ID:        entity.ID,
		Username:  entity.Username,
		Email:     entity.Email,
		Role:      entity.Role,
		CreatedAt: entity.CreatedAt,
		UpdatedAt: entity.UpdatedAt,
	}
}

func mapUpdatePasswordDtoToString(dto *UpdatePasswordDto) string {
	return dto.Password
}
func mapUpdateEmailDtoToString(dto *UpdateEmailDto) string {
	return dto.Email
}
func mapUpdateUsernameDtoToString(dto *UpdateUsernameDto) string {
	return dto.Username
}
func mapUpdateRoleDtoToString(dto *UpdateRoleDto) string {
	return dto.Role
}
