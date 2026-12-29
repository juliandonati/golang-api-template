package user

// No hay un tipo para el mapper, ya que son solo funciones sueltas que no requieren de ningún atributo guardado.
func mapCreateUserDtoToEntity(dto *CreateUserDTO) *User {
	return &User{
		Username: dto.Username,
		Email:    dto.Email,
		Password: dto.Password,
		Role:     dto.Role,
	}
}

func MapEntityToCreatedUserDto(entity *User) *CreatedUserDTO {
	return &CreatedUserDTO{
		ID:        entity.ID,
		Username:  entity.Username,
		Email:     entity.Email,
		Role:      entity.Role,
		CreatedAt: entity.CreatedAt,
	}
}

func mapEntityToUserPublicInfoDto(entity *User) *UserPublicInfoDTO {
	return &UserPublicInfoDTO{
		ID:       entity.ID,
		Username: entity.Username,
	}
}

func mapEntityToUserPrivateInfoDto(entity *User) *UserPrivateInfoDTO {
	return &UserPrivateInfoDTO{
		ID:        entity.ID,
		Username:  entity.Username,
		Email:     entity.Email,
		Role:      entity.Role,
		State:     entity.State,
		CreatedAt: entity.CreatedAt,
		UpdatedAt: entity.UpdatedAt,
	}
}

func mapUpdatePasswordDtoToString(dto *UpdatePasswordDTO) string {
	return dto.Password
}
func mapUpdateEmailDtoToString(dto *UpdateEmailDTO) string {
	return dto.Email
}
func mapUpdateUsernameDtoToString(dto *UpdateUsernameDTO) string {
	return dto.Username
}
func mapUpdateRoleDtoToString(dto *UpdateRoleDTO) string {
	return dto.Role
}
