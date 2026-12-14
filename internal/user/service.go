package user

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/golang-api-template/internal/errorx"
	"github.com/golang-api-template/internal/securityx"
	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"
)

type Repository interface {
	registerUser(ctx context.Context, user *User) error
	getByID(ctx context.Context, id uint64) (*User, error)
	existsByUsername(ctx context.Context, username string) (bool, error)
	existsByEmail(ctx context.Context, email string) (bool, error)
	getByUsername(ctx context.Context, username string) (*User, error)
}

type service struct {
	repository  Repository
	jwtKey      string
	jwtDuration string
}

func NewService(r Repository, jwtKey string, jwtDuration string) *service {
	return &service{repository: r, jwtKey: jwtKey, jwtDuration: jwtDuration}
}

func (s *service) registerUser(ctx context.Context, user *User) error {
	existsByEmail, errEBE := s.repository.existsByEmail(ctx, user.Email)
	if errEBE != nil {
		return errorx.InternalError
	}
	if existsByEmail {
		return errorx.NewAppError(http.StatusConflict, "El email ingresado ya se encuentra en uso")
	}

	existsByUsername, errEBU := s.repository.existsByUsername(ctx, user.Username)
	if errEBU != nil {
		return errorx.InternalError
	}
	if existsByUsername {
		return errorx.NewAppError(http.StatusConflict, "El nombre de usuario ingresado ya se encuentra en uso")
	}

	// Hasheo de contraseña
	hashedPassword, errHash := securityx.HashPassword(user.Password)
	if errHash != nil {
		log.Printf("Error al hashear la contraseña de %s:\n%s", user.Username, errHash.Error())
		return errorx.InternalError
	}
	user.Password = string(hashedPassword)

	if err := s.repository.registerUser(ctx, user); err != nil {
		return errorx.InternalError
	}

	return nil
}

func (s *service) getByID(ctx context.Context, id uint64) (*User, error) {
	user, err := s.repository.getByID(ctx, id)

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errorx.NewResourceNotFoundError("Usuario no encontrado")
		}
		return nil, errorx.InternalError
	}
	return user, nil
}

func (s *service) login(ctx context.Context, loginEntity *User) (*TokenDetails, error) {
	user, err := s.repository.getByUsername(ctx, loginEntity.Username)

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errorx.UnauthorizedLoginError
		}
		log.Printf("ERROR, no se ha podido recuperar el usuario de nombre %s:\n%s", loginEntity.Username, err.Error())
		return nil, errorx.InternalError
	}

	if !securityx.Matches(user.Password, loginEntity.Password) {
		return nil, errorx.UnauthorizedLoginError
	}

	jwtDurationNumber, errDurationNumber := strconv.Atoi(s.jwtDuration)
	if errDurationNumber != nil {
		log.Printf("ERROR, no se pudo recuperar el valor entero de la duración del JWT:\n%s", errDurationNumber.Error())
		return nil, errorx.InternalError
	}

	unsignedToken := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		UserClaims{
			Username: user.Username,
			Role:     user.Role,
			RegisteredClaims: jwt.RegisteredClaims{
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

	return &TokenDetails{AccessToken: signedToken, TokenDurationNumber: jwtDurationNumber}, nil
}
