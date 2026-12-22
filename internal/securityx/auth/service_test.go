package auth

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/golang-api-template/internal/errorx"
	"github.com/golang-api-template/internal/user"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockRepository struct {
	mock.Mock
}

func (m *mockRepository) GetByUsername(c context.Context, username string) (*user.User, error) {
	args := m.Called(c, username)
	var u *user.User
	if args.Get(0) != nil {
		u = args.Get(0).(*user.User)
	}

	return u, args.Error(1)
}
func (m *mockRepository) ExistsByUsername(c context.Context, username string) (bool, error) {
	args := m.Called(c, username)

	return args.Bool(0), args.Error(1)
}
func (m *mockRepository) ExistsByEmail(c context.Context, email string) (bool, error) {
	args := m.Called(c, email)

	return args.Bool(0), args.Error(1)
}
func (m *mockRepository) SaveUser(c context.Context, user *user.User) error {
	args := m.Called(c, user)

	return args.Error(0)
}

var jwtKey, jwtDuration string

func TestMain(m *testing.M) {
	jwtKey = "jwtKeyParaTesting"
	jwtDuration = "600"

	m.Run()
}
func TestRegisterUserReturnsUserSuccessfully(t *testing.T) {
	// Arrange
	mockUsername, mockEmail, mockPassword := "carlitos", "carlos123@email.com", "Password123!"
	createdAt, updatedAt := time.Now().UTC(), time.Now().UTC()
	userToRegister := &user.User{
		Username: mockUsername,
		Email:    mockEmail,
		Password: mockPassword,
		Role:     user.ROLE_USER,
	}
	mockRepo := new(mockRepository)
	mockRepo.On("ExistsByEmail", mock.Anything, mockEmail).Return(false, nil).Once()
	mockRepo.On("ExistsByUsername", mock.Anything, mockUsername).Return(false, nil).Once()
	mockRepo.On("SaveUser", mock.Anything, userToRegister).Run(
		func(args mock.Arguments) {
			var userToSave *user.User

			if args.Get(1) != nil {
				userToSave = args.Get(1).(*user.User)
			}

			userToSave.Id = 7
			userToSave.CreatedAt = createdAt
			userToSave.UpdatedAt = updatedAt
		}).Return(nil).Once()
	service := NewService(mockRepo, jwtKey, jwtDuration)
	ctx := t.Context()

	// Act
	err := service.registerUser(ctx, userToRegister)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, userToRegister)
	assert.NotNil(t, userToRegister.Id)
	assert.Equal(t, mockUsername, userToRegister.Username, "El nombre de usuario devuelto %s no es el esperado %s", userToRegister.Username, mockUsername)
	assert.Equal(t, mockEmail, userToRegister.Email, "El email devuelto %s no es el esperado %s", userToRegister.Email, mockEmail)
	assert.NotEqual(t, mockPassword, userToRegister.Password, "La contraseña %s no difiere de la entregada %s (tiene que ser encriptada)", userToRegister.Password, mockPassword)
	assert.Equal(t, createdAt, userToRegister.CreatedAt, "El tiempo de creación devuelto %v no es el esperado %v", userToRegister.CreatedAt, createdAt)
	assert.Equal(t, updatedAt, userToRegister.UpdatedAt, "El tiempo de actualización devuelto %v no es el esperado %v", userToRegister.UpdatedAt, updatedAt)
}
func TestRegisterUserReturnsConflictBecauseOfEmail(t *testing.T) {
	// Arrange
	mockUsername, mockEmail, mockPassword := "carlitos", "carlos123@email.com", "Password123!"
	userToRegister := &user.User{
		Username: mockUsername,
		Email:    mockEmail,
		Password: mockPassword,
		Role:     user.ROLE_USER,
	}
	mockRepo := new(mockRepository)
	mockRepo.On("ExistsByEmail", mock.Anything, mockEmail).Return(true, nil).Once()
	mockRepo.AssertNotCalled(t, "ExistsByUsername", mock.Anything, mock.Anything)
	service := NewService(mockRepo, jwtKey, jwtDuration)
	ctx := t.Context()

	// Act
	err := service.registerUser(ctx, userToRegister)

	// Assert
	assert.NotNil(t, err, "El método debió lanzar un error y no lo hizo")
	assert.ErrorIs(t, err, errorx.NewAppError(http.StatusConflict, ""), "El error debía ser un NotFound, pero fue devuelto un %v", err.Error())
}
func TestRegisterUserReturnsConflictBecauseOfUsername(t *testing.T) {
	// Arrange
	mockUsername, mockEmail, mockPassword := "carlitos", "carlos123@email.com", "Password123!"
	userToRegister := &user.User{
		Username: mockUsername,
		Email:    mockEmail,
		Password: mockPassword,
		Role:     user.ROLE_USER,
	}
	mockRepo := new(mockRepository)
	mockRepo.On("ExistsByEmail", mock.Anything, mockEmail).Return(false, nil).Once()
	mockRepo.On("ExistsByUsername", mock.Anything, mockUsername).Return(true, nil).Once()
	service := NewService(mockRepo, jwtKey, jwtDuration)
	ctx := t.Context()

	// Act
	err := service.registerUser(ctx, userToRegister)

	// Assert
	assert.NotNil(t, err, "El método debió lanzar un error y no lo hizo")
	assert.ErrorIs(t, err, errorx.NewAppError(http.StatusConflict, ""), "El error debía ser un NotFound, pero fue devuelto un %v", err.Error())
}

func TestLoginUserReturnsJWTSuccessfully(t *testing.T) {
	// Arrange

	// Act
	// Assert
}

func TestLoginUserReturnsUnauthorizedBecauseOfUnexistentUser(t *testing.T) {
	// Arrange
	// Act
	// Assert
}

func TestLoginUserReturnsUnauthorizedBecauseOfWrongPassword(t *testing.T) {
	// Arrange
	// Act
	// Assert
}
