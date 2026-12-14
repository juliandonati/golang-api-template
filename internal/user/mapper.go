package user

// No hay un tipo para el mapper, ya que son solo funciones sueltas que no requieren de ningún atributo guardado.
func mapRegisterDtoToEntity(dto *RegisterDto) *User {
	return &User{
		Username: dto.Username,
		Email:    dto.Email,
		Password: dto.Password,
		Role:     ROLE_USER,
	}
}

func mapLoginDtoToEntity(dto *LoginDto) *User {
	return &User{
		Username: dto.Username,
		Password: dto.Password,
	}
}

func mapEntityToCreatedUserDto(entity *User) *CreatedUserDto {
	return &CreatedUserDto{
		Id:        entity.Id,
		Username:  entity.Username,
		Email:     entity.Email,
		Role:      entity.Role,
		CreatedAt: entity.CreatedAt,
		UpdatedAt: entity.UpdatedAt,
	}
}

func mapEntityToUserPublicInfoDto(entity *User) *UserPublicInfoDto {
	return &UserPublicInfoDto{
		Id:       entity.Id,
		Username: entity.Username,
	}
}
