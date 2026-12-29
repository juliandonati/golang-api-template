package user

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/golang-api-template/internal/errorx"
	"github.com/golang-api-template/internal/securityx/hasher"
	"github.com/golang-api-template/internal/state"
	"gorm.io/gorm"
)

type Repository interface {
	GetByID(ctx context.Context, id uint64) (*User, error)
	ExistsByUsername(c context.Context, username string) (bool, error)
	ExistsByEmail(c context.Context, email string) (bool, error)
	SaveUser(ctx context.Context, user *User) error
	UpdatePassword(ctx context.Context, id uint64, newPassword string) error
	UpdateEmail(ctx context.Context, id uint64, newEmail string) error
	UpdateUsername(ctx context.Context, id uint64, newUsername string) error
	UpdateRole(ctx context.Context, id uint64, newRole string) error
	DeactivateUser(ctx context.Context, id uint64) error
	ReactivateUser(ctx context.Context, id uint64) error
	BanUser(ctx context.Context, id uint64) error
	DeleteByID(ctx context.Context, id uint64) error
}

type service struct {
	repository Repository
}

func NewService(r Repository) *service {
	return &service{repository: r}
}

func (s *service) getByID(ctx context.Context, id uint64) (*User, error) {
	user, err := s.repository.GetByID(ctx, id)

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errorx.NewResourceNotFoundError("Usuario no encontrado")
		}
		return nil, errorx.InternalError
	}
	return user, nil
}

func (s *service) createUser(ctx context.Context, user *User) error {
	existsByEmail, errEBE := s.repository.ExistsByEmail(ctx, user.Email)
	if errEBE != nil {
		return errorx.InternalError
	}
	if existsByEmail {
		return errorx.NewAppError(http.StatusConflict, "El email ingresado ya se encuentra en uso")
	}

	existsByUsername, errEBU := s.repository.ExistsByUsername(ctx, user.Username)
	if errEBU != nil {
		return errorx.InternalError
	}
	if existsByUsername {
		return errorx.NewAppError(http.StatusConflict, "El nombre de usuario ingresado ya se encuentra en uso")
	}

	// Hasheo de contraseña
	hashedPassword, errHash := hasher.HashPassword(user.Password)
	if errHash != nil {
		log.Printf("Error al hashear la contraseña de %s:\n%s", user.Username, errHash.Error())
		return errorx.InternalError
	}
	user.Password = string(hashedPassword)

	if err := s.repository.SaveUser(ctx, user); err != nil {
		return errorx.InternalError
	}

	return nil
}

// Hacer metodo que reciba la contra vieja y la nueva, para usarla en el endpoint para actualizarla como un usuario
func (s *service) updatePassword(ctx context.Context, id uint64, newPassword string) error {
	// Hasheo de contraseña
	hashedPassword, errHash := hasher.HashPassword(newPassword)
	if errHash != nil {
		log.Printf("Error al hashear la contraseña del usuario de ID %d:\n%s", id, errHash.Error())
		return errorx.InternalError
	}
	newPassword = string(hashedPassword)

	err := s.repository.UpdatePassword(ctx, id, newPassword)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errorx.NewResourceNotFoundError("El usuario cuya contraseña intentas actualizar no existe")
		}
		return errorx.InternalError
	}

	return nil
}

func (s *service) updateEmail(ctx context.Context, id uint64, newEmail string) error {
	existsByEmail, err := s.repository.ExistsByEmail(ctx, newEmail)
	if err != nil {
		return errorx.InternalError
	}
	if existsByEmail {
		return errorx.NewAppError(http.StatusConflict, "El email ingresado ya se encuentra en uso")
	}

	err = s.repository.UpdateEmail(ctx, id, newEmail)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errorx.NewResourceNotFoundError("El id ingresado no corresponde a ningún usuario")
		}
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return errorx.NewAppError(http.StatusConflict, "El email ingresado ya se encuentra en uso")
		}
		return errorx.InternalError
	}
	return nil
}

func (s *service) updateUsername(ctx context.Context, id uint64, newUsername string) error {
	existsByEmail, err := s.repository.ExistsByUsername(ctx, newUsername)
	if err != nil {
		return errorx.InternalError
	}
	if existsByEmail {
		return errorx.NewAppError(http.StatusConflict, "El username ingresado ya se encuentra en uso")
	}

	err = s.repository.UpdateUsername(ctx, id, newUsername)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errorx.NewResourceNotFoundError("El id ingresado no corresponde a ningún usuario")
		}
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return errorx.NewAppError(http.StatusConflict, "El username ingresado ya se encuentra en uso")
		}
		return errorx.InternalError
	}
	return nil
}

func (s *service) updateRole(ctx context.Context, id uint64, newRole string) error {
	err := s.repository.UpdateRole(ctx, id, newRole)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errorx.NewResourceNotFoundError("El id ingresado no corresponde a ningún usuario")
		}
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return errorx.NewAppError(http.StatusConflict, "El rol ingresado ya se encuentra en uso")
		}
		return errorx.InternalError
	}
	return nil
}

func (s *service) deactivateUser(ctx context.Context, id uint64) error {
	user, err := s.repository.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errorx.NewResourceNotFoundError("El id ingresado no corresponde a ningun usuario")
		}
		return errorx.InternalError
	}
	if user.State == state.STATE_BANNED {
		return errorx.NewAppError(http.StatusConflict, "El usuario se encuentra baneado permanentemente. Esto es irreversible.")
	}

	err = s.repository.DeactivateUser(ctx, id)
	if err != nil {
		return errorx.InternalError
	}

	return nil
}

func (s *service) reactivateUser(ctx context.Context, id uint64) error {
	user, err := s.repository.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errorx.NewResourceNotFoundError("El id ingresado no corresponde a ningun usuario")
		}
		return errorx.InternalError
	}
	if user.State == state.STATE_BANNED {
		return errorx.NewAppError(http.StatusConflict, "El usuario se encuentra baneado permanentemente. Esto es irreversible.")
	}

	err = s.repository.ReactivateUser(ctx, id)
	if err != nil {
		return errorx.InternalError
	}

	return nil
}

func (s *service) banUser(ctx context.Context, id uint64) error {
	err := s.repository.BanUser(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errorx.NewResourceNotFoundError("El id ingresado no corresponde a ningun usuario")
		}
		return errorx.InternalError
	}

	return nil
}

func (s *service) deleteUserByID(ctx context.Context, id uint64) error {
	err := s.repository.DeleteByID(ctx, id)

	if err != nil {
		return errorx.InternalError
	}

	// No importa si no se encuentra el recurso, ya que devolveré 204 No Content para la idempotencia
	return nil
}
