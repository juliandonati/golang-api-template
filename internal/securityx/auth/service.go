package auth

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"

	"github.com/golang-api-template/internal/errorx"
	"github.com/golang-api-template/internal/securityx"
	"github.com/golang-api-template/internal/securityx/hasher"
	"github.com/golang-api-template/internal/state"
	"github.com/golang-api-template/internal/user"
)

type UserRepository interface {
	GetByUsername(c context.Context, username string) (*user.User, error)
	ExistsByUsername(c context.Context, username string) (bool, error)
	ExistsByEmail(c context.Context, email string) (bool, error)
	SaveUser(c context.Context, user *user.User) error
}

type service struct {
	repository  UserRepository
	jwtKey      string
	jwtDuration string
}

func NewService(r UserRepository, jwtKey string, jwtDuration string) *service {
	return &service{
		repository:  r,
		jwtKey:      jwtKey,
		jwtDuration: jwtDuration,
	}
}

func (s *service) loginUser(ctx context.Context, loginEntity *user.User) (*securityx.TokenDetails, error) {
	user, err := s.repository.GetByUsername(ctx, loginEntity.Username)

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errorx.UnauthorizedLoginError
		}
		log.Printf("ERROR, no se ha podido recuperar el usuario de nombre %s:\n%s", loginEntity.Username, err.Error())
		return nil, errorx.InternalError
	}

	if !hasher.Matches(user.Password, loginEntity.Password) {
		return nil, errorx.UnauthorizedLoginError
	}

	if user.State == state.STATE_INACTIVE {
		return nil, errorx.NewAppError(http.StatusForbidden, "Cuenta desactivada")
	}

	if user.State == state.STATE_BANNED {
		return nil, errorx.NewAppError(http.StatusForbidden, "Cuenta baneada permanentemente")
	}

	jwtDurationNumber, errDurationNumber := strconv.Atoi(s.jwtDuration)
	if errDurationNumber != nil {
		log.Printf("ERROR, no se pudo recuperar el valor entero de la duración del JWT:\n%s", errDurationNumber.Error())
		return nil, errorx.InternalError
	}

	unsignedToken := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		securityx.UserClaims{
			Role: user.Role,
			RegisteredClaims: jwt.RegisteredClaims{
				Subject:   fmt.Sprintf("%d", user.ID),
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(jwtDurationNumber) * time.Second)),
				IssuedAt:  jwt.NewNumericDate(time.Now()),
			},
		},
	)

	signedToken, errSignToken := unsignedToken.SignedString([]byte(s.jwtKey))
	if errSignToken != nil {
		log.Printf("ERROR, no se pudo crear el JWT para %s:\n %s", user.Username, errSignToken.Error())
		return nil, errorx.InternalError
	}

	return &securityx.TokenDetails{AccessToken: signedToken, TokenDurationNumber: jwtDurationNumber}, nil
}

func (s *service) registerUser(ctx context.Context, user *user.User) error {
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
