package auth

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/golang-api-template/internal/errorx"
	"github.com/golang-api-template/internal/role"
	"github.com/golang-api-template/internal/securityx/hasher"
	"github.com/golang-api-template/internal/securityx/jwtx"
	"github.com/golang-api-template/internal/state"
	"github.com/golang-api-template/internal/user"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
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

func TestRegisterUserReturnsUserSuccessfully(t *testing.T) {
	// Arrange
	mockUsername, mockEmail, mockPassword := "carlitos", "carlos123@email.com", "Password123!"
	createdAt, updatedAt := time.Now().UTC(), time.Now().UTC()
	userToRegister := &user.User{
		Username: mockUsername,
		Email:    mockEmail,
		Password: mockPassword,
		Role:     role.ROLE_USER,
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

			userToSave.ID = 7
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
	assert.Equal(t, uint64(7), userToRegister.ID)
	assert.Equal(t, mockUsername, userToRegister.Username, "El nombre de usuario devuelto %s no es el esperado %s", userToRegister.Username, mockUsername)
	assert.Equal(t, mockEmail, userToRegister.Email, "El email devuelto %s no es el esperado %s", userToRegister.Email, mockEmail)
	assert.NotEqual(t, mockPassword, userToRegister.Password, "La contraseña %s no difiere de la entregada %s (tiene que ser encriptada)", userToRegister.Password, mockPassword)
	assert.Equal(t, createdAt, userToRegister.CreatedAt, "El tiempo de creación devuelto %v no es el esperado %v", userToRegister.CreatedAt, createdAt)
	assert.Equal(t, updatedAt, userToRegister.UpdatedAt, "El tiempo de actualización devuelto %v no es el esperado %v", userToRegister.UpdatedAt, updatedAt)
	mockRepo.AssertExpectations(t)
}
func TestRegisterUserReturnsConflictBecauseOfEmail(t *testing.T) {
	// Arrange
	mockUsername, mockEmail, mockPassword := "carlitos", "carlos123@email.com", "Password123!"
	userToRegister := &user.User{
		Username: mockUsername,
		Email:    mockEmail,
		Password: mockPassword,
		Role:     role.ROLE_USER,
	}
	mockRepo := new(mockRepository)
	mockRepo.On("ExistsByEmail", mock.Anything, mockEmail).Return(true, nil).Once()
	mockRepo.AssertNotCalled(t, "ExistsByUsername", mock.Anything, mock.Anything)
	service := NewService(mockRepo, jwtKey, jwtDuration)
	ctx := t.Context()

	// Act
	err := service.registerUser(ctx, userToRegister)

	// Assert
	assert.Error(t, err, "El método debió lanzar un error y no lo hizo")
	assert.ErrorIs(t, err, errorx.NewAppError(http.StatusConflict, ""), "El error debía ser de conflicto, pero fue devuelto un %v", err.Error())
	mockRepo.AssertNotCalled(t, "ExistsByUsername", mock.Anything, mock.Anything)
	mockRepo.AssertExpectations(t)
}
func TestRegisterUserReturnsConflictBecauseOfUsername(t *testing.T) {
	// Arrange
	mockUsername, mockEmail, mockPassword := "carlitos", "carlos123@email.com", "Password123!"
	userToRegister := &user.User{
		Username: mockUsername,
		Email:    mockEmail,
		Password: mockPassword,
		Role:     role.ROLE_USER,
	}
	mockRepo := new(mockRepository)
	mockRepo.On("ExistsByEmail", mock.Anything, mockEmail).Return(false, nil).Once()
	mockRepo.On("ExistsByUsername", mock.Anything, mockUsername).Return(true, nil).Once()
	service := NewService(mockRepo, jwtKey, jwtDuration)
	ctx := t.Context()

	// Act
	err := service.registerUser(ctx, userToRegister)

	// Assert
	assert.Error(t, err, "El método debió lanzar un error y no lo hizo")
	assert.ErrorIs(t, err, errorx.NewAppError(http.StatusConflict, ""), "El error debía ser de conflicto, pero fue devuelto un %v", err.Error())
	mockRepo.AssertExpectations(t)
}

func TestRegisterUserReturnsInternalErrorBecauseOfDBError(t *testing.T) {
	// Arrange
	mockUsername, mockEmail, mockPassword := "carlitos", "carlos123@email.com", "Password123!"
	userToRegister := &user.User{
		Username: mockUsername,
		Email:    mockEmail,
		Password: mockPassword,
		Role:     role.ROLE_USER,
	}
	mockRepo := new(mockRepository)
	mockRepo.On("ExistsByEmail", mock.Anything, mockEmail).Return(false, nil).Once()
	mockRepo.On("ExistsByUsername", mock.Anything, mockUsername).Return(false, nil).Once()
	mockRepo.On("SaveUser", mock.Anything, userToRegister).Return(errors.New("db internal error")).Once()
	service := NewService(mockRepo, jwtKey, jwtDuration)
	ctx := t.Context()

	// Act
	err := service.registerUser(ctx, userToRegister)

	// Assert
	assert.Error(t, err, "El método debió lanzar un error y no lo hizo")
	assert.ErrorIs(t, err, errorx.InternalError)
	mockRepo.AssertExpectations(t)
}

func TestLoginUserReturnsJWTSuccessfully(t *testing.T) {
	// Arrange
	mockID, mockUsername, mockPassword := 1, "carlitos", "Password123!"
	userToLogin := &user.User{
		Username: mockUsername,
		Password: mockPassword,
		State:    state.STATE_ACTIVE,
	}
	hashedMockPassword, errHash := hasher.HashPassword(mockPassword)
	require.NoError(t, errHash, "No se pudo hashear la contraseña de prueba: %v", errHash)
	mockRepo := new(mockRepository)
	mockRepo.On("GetByUsername", mock.Anything, mockUsername).Return(
		&user.User{
			ID:       uint64(mockID),
			Username: mockUsername,
			Password: string(hashedMockPassword),
			Role:     role.ROLE_USER,
		}, nil).Once()
	service := NewService(mockRepo, jwtKey, jwtDuration)
	ctx := t.Context()
	// Act
	tokenDetails, err := service.loginUser(ctx, userToLogin)
	// Assert
	require.NoError(t, err)
	require.NotNil(t, tokenDetails, "tokenDetails no debería haber devuelto nil")
	userClaims, errJWT := jwtx.ValidateJWTAndGetClaims(tokenDetails.AccessToken, []byte(jwtKey))
	require.NoError(t, errJWT)
	assert.NotNil(t, userClaims, "Las UserClaims del token no deberían ser nil")
	subjectNumber, errPUint := strconv.ParseUint(userClaims.Subject, 10, 64)
	require.NoError(t, errPUint, "Falló ParseUint con sub = %s, error = %v", userClaims.Subject, errPUint)
	assert.Equal(t, uint64(mockID), subjectNumber, "El subject del token debería ser un ID = %d pero es %v", mockID, userClaims.Subject)
	assert.Equal(t, role.ROLE_USER, userClaims.Role, "El rol del token debería ser %s pero es %s", role.ROLE_USER, userClaims.Role)

	jwtDurationNumber, errAtoi := strconv.Atoi(jwtDuration)
	require.NoError(t, errAtoi)
	assert.Equal(t, jwtDurationNumber, tokenDetails.TokenDurationNumber, "La duración del token es %d pero debería ser %s", tokenDetails.TokenDurationNumber, jwtDuration)

	require.NotNil(t, userClaims.ExpiresAt)
	assert.WithinDuration(t, time.Now().Add(time.Duration(jwtDurationNumber)*time.Second).UTC(),
		userClaims.ExpiresAt.Time, time.Duration(5*time.Second),
		"El JWT debería expirar %d segundos luego de su fecha de expiración", jwtDurationNumber)
	mockRepo.AssertExpectations(t)
}

func TestLoginUserReturnsUnauthorizedBecauseOfUnexistentUser(t *testing.T) {
	// Arrange
	mockUsername := "pedrito12312412"
	mockUser := &user.User{Username: mockUsername, Password: "1234"}
	mockRepo := new(mockRepository)
	mockRepo.On("GetByUsername", mock.Anything, mockUsername).Return(nil, gorm.ErrRecordNotFound).Once()
	service := NewService(mockRepo, jwtKey, jwtDuration)
	ctx := t.Context()

	// Act
	tokenDetails, err := service.loginUser(ctx, mockUser)

	// Assert
	require.Error(t, err)
	assert.ErrorIs(t, err, errorx.UnauthorizedLoginError)
	assert.Nil(t, tokenDetails)
	mockRepo.AssertExpectations(t)
}

func TestLoginUserReturnsUnauthorizedBecauseOfWrongPassword(t *testing.T) {
	// Arrange
	mockUsername := "carlitos"
	mockUser := &user.User{Username: mockUsername, Password: "123"}
	mockRepo := new(mockRepository)
	hashedMockPassword, errHash := hasher.HashPassword("1234")
	require.NoError(t, errHash)
	mockRepo.On("GetByUsername", mock.Anything, mockUsername).Return(&user.User{Username: mockUsername, Password: string(hashedMockPassword)}, nil).Once()
	service := NewService(mockRepo, jwtKey, jwtDuration)
	ctx := t.Context()

	// Act
	tokenDetails, err := service.loginUser(ctx, mockUser)

	// Assert
	require.Error(t, err)
	assert.ErrorIs(t, err, errorx.UnauthorizedLoginError)
	assert.Nil(t, tokenDetails)
	mockRepo.AssertExpectations(t)
}

func TestLoginUserReturnsForbiddenWhenAccountIsInactiveOrBanned(t *testing.T) {
	testCases := []struct {
		name  string
		state string
	}{
		{name: "InactiveAccount", state: "INACTIVE"},
		{name: "BannedAccount", state: "BANNED"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			// Arrange
			mockUsername, mockPassword := "carlitos", "Password123!"
			mockUser := &user.User{Username: mockUsername, Password: mockPassword}
			hashedMockPassword, errHash := hasher.HashPassword(mockPassword)
			require.NoError(t, errHash)
			mockRepo := new(mockRepository)
			mockRepo.On("GetByUsername", mock.Anything, mockUsername).Return(
				&user.User{
					Username: mockUsername,
					Password: string(hashedMockPassword),
					State:    testCase.state,
				}, nil).Once()
			service := NewService(mockRepo, jwtKey, jwtDuration)

			// Act
			tokenDetails, err := service.loginUser(t.Context(), mockUser)

			// Assert
			require.Error(t, err)
			assert.ErrorIs(t, err, errorx.NewAppError(http.StatusForbidden, ""))
			assert.Nil(t, tokenDetails)
			mockRepo.AssertExpectations(t)
		})
	}
}

func TestLoginUserReturnsInternalErrorBecauseOfDBError(t *testing.T) {
	// Arrange
	mockUsername := "carlitos"
	mockUser := &user.User{Username: mockUsername, Password: "123"}
	mockRepo := new(mockRepository)
	mockRepo.On("GetByUsername", mock.Anything, mockUsername).Return(nil, errors.New("db internal error")).Once()
	service := NewService(mockRepo, jwtKey, jwtDuration)
	ctx := t.Context()

	// Act
	tokenDetails, err := service.loginUser(ctx, mockUser)

	// Assert
	require.Error(t, err)
	assert.ErrorIs(t, err, errorx.InternalError)
	assert.Nil(t, tokenDetails)
	mockRepo.AssertExpectations(t)
}
