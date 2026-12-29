package user

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/golang-api-template/internal/errorx"
	"github.com/golang-api-template/internal/role"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

type mockRepository struct {
	mock.Mock
}

func (m *mockRepository) GetByID(ctx context.Context, id uint64) (*User, error) {
	args := m.Called(ctx, id)

	var user *User
	if args.Get(0) != nil {
		user = args.Get(0).(*User)
	}
	return user, args.Error(1)
}

func (m *mockRepository) SaveUser(ctx context.Context, user *User) error {
	args := m.Called(ctx, user)

	return args.Error(0)
}

func (m *mockRepository) UpdatePassword(ctx context.Context, id uint64, newPassword string) error {
	args := m.Called(ctx, id, newPassword)

	return args.Error(0)
}

func (m *mockRepository) UpdateUsername(ctx context.Context, id uint64, newUsername string) error {
	args := m.Called(ctx, id, newUsername)

	return args.Error(0)
}

func (m *mockRepository) UpdateEmail(ctx context.Context, id uint64, newEmail string) error {
	args := m.Called(ctx, id, newEmail)

	return args.Error(0)
}

func (m *mockRepository) UpdateRole(ctx context.Context, id uint64, newRole string) error {
	args := m.Called(ctx, id, newRole)

	return args.Error(0)
}

func (m *mockRepository) DeactivateUser(ctx context.Context, id uint64) error {
	args := m.Called(ctx, id)

	return args.Error(0)
}

func (m *mockRepository) ReactivateUser(ctx context.Context, id uint64) error {
	args := m.Called(ctx, id)

	return args.Error(0)
}

func (m *mockRepository) BanUser(ctx context.Context, id uint64) error {
	args := m.Called(ctx, id)

	return args.Error(0)
}

func (m *mockRepository) ExistsByUsername(c context.Context, username string) (bool, error) {
	args := m.Called(c, username)

	return args.Bool(0), args.Error(1)
}
func (m *mockRepository) ExistsByEmail(c context.Context, email string) (bool, error) {
	args := m.Called(c, email)

	return args.Bool(0), args.Error(1)
}
func (m *mockRepository) DeleteByID(c context.Context, id uint64) error {
	args := m.Called(c, id)

	return args.Error(0)
}

func TestCreateUserReturnsUserSuccessfully(t *testing.T) {
	// Arrange
	mockUsername, mockEmail, mockPassword := "carlitos", "carlos123@email.com", "Password123!"
	createdAt, updatedAt := time.Now().UTC(), time.Now().UTC()
	userToCreate := &User{
		Username: mockUsername,
		Email:    mockEmail,
		Password: mockPassword,
		Role:     role.ROLE_USER,
	}
	mockRepo := new(mockRepository)
	mockRepo.On("ExistsByEmail", mock.Anything, mockEmail).Return(false, nil).Once()
	mockRepo.On("ExistsByUsername", mock.Anything, mockUsername).Return(false, nil).Once()
	mockRepo.On("SaveUser", mock.Anything, userToCreate).Run(
		func(args mock.Arguments) {
			var userToSave *User

			if args.Get(1) != nil {
				userToSave = args.Get(1).(*User)
			}

			userToSave.ID = 7
			userToSave.CreatedAt = createdAt
			userToSave.UpdatedAt = updatedAt
		}).Return(nil).Once()
	service := NewService(mockRepo)
	ctx := t.Context()

	// Act
	err := service.createUser(ctx, userToCreate)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, userToCreate)
	assert.Equal(t, uint64(7), userToCreate.ID)
	assert.Equal(t, mockUsername, userToCreate.Username, "El nombre de usuario devuelto %s no es el esperado %s", userToCreate.Username, mockUsername)
	assert.Equal(t, mockEmail, userToCreate.Email, "El email devuelto %s no es el esperado %s", userToCreate.Email, mockEmail)
	assert.NotEqual(t, mockPassword, userToCreate.Password, "La contraseña %s no difiere de la entregada %s (tiene que ser encriptada)", userToCreate.Password, mockPassword)
	assert.Equal(t, createdAt, userToCreate.CreatedAt, "El tiempo de creación devuelto %v no es el esperado %v", userToCreate.CreatedAt, createdAt)
	assert.Equal(t, updatedAt, userToCreate.UpdatedAt, "El tiempo de actualización devuelto %v no es el esperado %v", userToCreate.UpdatedAt, updatedAt)
	mockRepo.AssertExpectations(t)
}
func TestCreateUserReturnsConflictBecauseOfEmail(t *testing.T) {
	// Arrange
	mockUsername, mockEmail, mockPassword := "carlitos", "carlos123@email.com", "Password123!"
	userToCreate := &User{
		Username: mockUsername,
		Email:    mockEmail,
		Password: mockPassword,
		Role:     role.ROLE_USER,
	}
	mockRepo := new(mockRepository)
	mockRepo.On("ExistsByEmail", mock.Anything, mockEmail).Return(true, nil).Once()

	service := NewService(mockRepo)
	ctx := t.Context()

	// Act
	err := service.createUser(ctx, userToCreate)

	// Assert
	assert.Error(t, err, "El método debió lanzar un error y no lo hizo")
	assert.ErrorIs(t, err, errorx.NewAppError(http.StatusConflict, ""), "El error debía ser un Conflict, pero fue devuelto un %v", err.Error())
	mockRepo.AssertNotCalled(t, "ExistsByUsername", mock.Anything, mock.Anything)
	mockRepo.AssertExpectations(t)
}
func TestCreateUserReturnsConflictBecauseOfUsername(t *testing.T) {
	// Arrange
	mockUsername, mockEmail, mockPassword := "carlitos", "carlos123@email.com", "Password123!"
	userToCreate := &User{
		Username: mockUsername,
		Email:    mockEmail,
		Password: mockPassword,
		Role:     role.ROLE_USER,
	}
	mockRepo := new(mockRepository)
	mockRepo.On("ExistsByEmail", mock.Anything, mockEmail).Return(false, nil).Once()
	mockRepo.On("ExistsByUsername", mock.Anything, mockUsername).Return(true, nil).Once()
	service := NewService(mockRepo)
	ctx := t.Context()

	// Act
	err := service.createUser(ctx, userToCreate)

	// Assert
	assert.Error(t, err, "El método debió lanzar un error y no lo hizo")
	assert.ErrorIs(t, err, errorx.NewAppError(http.StatusConflict, ""), "El error debía ser un Conflict, pero fue devuelto un %v", err.Error())
	mockRepo.AssertExpectations(t)
}

func TestCreateUserReturnsInternalErrorBecauseOfDBError(t *testing.T) {
	// Arrange
	mockUsername, mockEmail, mockPassword := "carlitos", "carlos123@email.com", "Password123!"
	userToCreate := &User{
		Username: mockUsername,
		Email:    mockEmail,
		Password: mockPassword,
		Role:     role.ROLE_USER,
	}
	mockRepo := new(mockRepository)
	mockRepo.On("ExistsByEmail", mock.Anything, mockEmail).Return(false, nil).Once()
	mockRepo.On("ExistsByUsername", mock.Anything, mockUsername).Return(false, nil).Once()
	mockRepo.On("SaveUser", mock.Anything, userToCreate).Return(errors.New("db internal error")).Once()
	service := NewService(mockRepo)
	ctx := t.Context()

	// Act
	err := service.createUser(ctx, userToCreate)

	// Assert
	assert.Error(t, err, "El método debió lanzar un error y no lo hizo")
	assert.ErrorIs(t, err, errorx.InternalError)
	mockRepo.AssertExpectations(t)
}

func TestGetByIdReturnsExistingUser(t *testing.T) {
	// Arrange
	mockId, mockUsername, mockEmail, mockPHash, mockRole, mockCAt, mockUAt :=
		uint64(1), "pedro", "pedrito@gmail.com", "jd9s8afj298", role.ROLE_ADMIN,
		time.Date(2020, 11, 10, 2, 41, 1, 0, time.UTC),
		time.Date(2022, 11, 10, 2, 41, 1, 0, time.UTC)
	mockUser := &User{
		ID:        mockId,
		Username:  mockUsername,
		Email:     mockEmail,
		Password:  mockPHash,
		Role:      mockRole,
		CreatedAt: mockCAt,
		UpdatedAt: mockUAt,
	}
	mockRepo := new(mockRepository)
	mockRepo.On("GetByID", mock.Anything, uint64(1)).Return(mockUser, nil).Once()
	service := NewService(mockRepo)

	// Act
	user, err := service.getByID(t.Context(), uint64(1))

	// Assert
	require.NoError(t, err)
	assert.NotNil(t, user, "User es NIL y no debía serlo")

	assert.Equal(t, mockId, user.ID, "El id del usuario debía ser %d pero es %d", mockId, user.ID)
	assert.Equal(t, mockUsername, user.Username, "El username del usuario debía ser %s pero es %s", mockUsername, user.Username)
	assert.Equal(t, mockEmail, user.Email, "El email del usuario debía ser %s pero es %s", mockEmail, user.Email)
	assert.Equal(t, mockPHash, user.Password, "El passwordHash del usuario debía ser %s pero es %s", mockPHash, user.Password)
	assert.Equal(t, mockRole, user.Role, "El role del usuario debía ser %s pero es %s", mockRole, user.Role)
	assert.Equal(t, mockCAt, user.CreatedAt, "El createdAt del usuario debía ser %v pero es %v", mockCAt, user.CreatedAt)
	assert.Equal(t, mockUAt, user.UpdatedAt, "El updatedAt del usuario debía ser %v pero es %v", mockUAt, user.UpdatedAt)
	// Fijarse cuantas veces se ejecuta una función
	mockRepo.AssertExpectations(t)
}

func TestGetByIdThrowsNotFoundError(t *testing.T) {
	// Arrange
	mockRepo := new(mockRepository)
	mockRepo.On("GetByID", mock.Anything, uint64(3)).Return(nil, gorm.ErrRecordNotFound).Once()
	service := NewService(mockRepo)

	// Act
	user, err := service.getByID(t.Context(), uint64(3))

	// Assert
	assert.Nil(t, user, "User debería ser NIL y no lo es")
	require.ErrorIs(t, err, errorx.NewResourceNotFoundError(""))
	mockRepo.AssertExpectations(t)
}

var mockUserToUpdate = &User{
	ID:        uint64(8),
	Username:  "Charlie",
	Email:     "charliework@gmail.com",
	Password:  "jr9823fio34q",
	Role:      "ROLE_USER",
	CreatedAt: time.Date(2020, 11, 10, 2, 41, 1, 0, time.UTC),
	UpdatedAt: time.Date(2022, 11, 10, 2, 41, 1, 0, time.UTC),
}

func TestUpdatePasswordUpdatesItSuccessfully(t *testing.T) {
	// Arrange
	const newPassword = "nuevacontra"
	mockRepo := new(mockRepository)
	mockRepo.On("UpdatePassword", mock.Anything, mockUserToUpdate.ID, mock.MatchedBy(
		func(hashedPassword string) bool {
			// La contraseña guardada se supone que esta hasheada, por lo cual debe ser distinto su string al que introducimos
			return hashedPassword != newPassword
		})).Return(nil).Once()
	service := NewService(mockRepo)
	ctx := t.Context()
	// Act
	err := service.updatePassword(ctx, mockUserToUpdate.ID, newPassword)

	// Assert
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}
func TestUpdatePasswordReturnsNotFoundError(t *testing.T) {
	// Arrange
	const newPassword = "nuevacontra"
	const unexistentID uint64 = 999
	mockRepo := new(mockRepository)
	mockRepo.On("UpdatePassword", mock.Anything, unexistentID, mock.MatchedBy(
		func(hashedPassword string) bool {
			// La contraseña guardada se supone que esta hasheada, por lo cual debe ser distinto su string al que introducimos
			return hashedPassword != newPassword
		})).Return(gorm.ErrRecordNotFound).Once()
	service := NewService(mockRepo)
	ctx := t.Context()
	// Act
	err := service.updatePassword(ctx, unexistentID, newPassword)

	// Assert
	assert.Error(t, err)
	assert.ErrorIs(t, err, errorx.NewResourceNotFoundError(""))
	mockRepo.AssertExpectations(t)
}
func TestUpdatePasswordReturnsInternalError(t *testing.T) {
	// Arrange
	const newPassword = "nuevacontra"
	mockRepo := new(mockRepository)
	mockRepo.On("UpdatePassword", mock.Anything, mockUserToUpdate.ID, mock.MatchedBy(
		func(hashedPassword string) bool {
			// La contraseña guardada se supone que esta hasheada, por lo cual debe ser distinto su string al que introducimos
			return hashedPassword != newPassword
		})).Return(errors.New("internal error")).Once()
	service := NewService(mockRepo)
	ctx := t.Context()
	// Act
	err := service.updatePassword(ctx, mockUserToUpdate.ID, newPassword)

	// Assert
	assert.Error(t, err)
	assert.ErrorIs(t, err, errorx.InternalError)
	mockRepo.AssertExpectations(t)
}
func TestUpdateUsernameUpdatesItSuccessfully(t *testing.T) {
	// Arrange
	const newUsername = "nuevousername"
	mockRepo := new(mockRepository)
	mockRepo.On("ExistsByUsername", mock.Anything, newUsername).Return(false, nil)
	mockRepo.On("UpdateUsername", mock.Anything, mockUserToUpdate.ID, newUsername).Return(nil).Once()
	service := NewService(mockRepo)
	ctx := t.Context()
	// Act
	err := service.updateUsername(ctx, mockUserToUpdate.ID, newUsername)

	// Assert
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestUpdateUsernameReturnsNotFoundError(t *testing.T) {
	// Arrange
	const newUsername = "nuevousername"
	mockRepo := new(mockRepository)
	mockRepo.On("ExistsByUsername", mock.Anything, newUsername).Return(false, nil)
	mockRepo.On("UpdateUsername", mock.Anything, mockUserToUpdate.ID, newUsername).Return(gorm.ErrRecordNotFound).Once()
	service := NewService(mockRepo)
	ctx := t.Context()
	// Act
	err := service.updateUsername(ctx, mockUserToUpdate.ID, newUsername)

	// Assert
	assert.Error(t, err)
	assert.ErrorIs(t, err, errorx.NewResourceNotFoundError(""))
	mockRepo.AssertExpectations(t)
}

func TestUpdateUsernameReturnsConflictErrorBecauseOfGORM(t *testing.T) {
	// Arrange
	const newUsername = "nuevousername"
	mockRepo := new(mockRepository)
	mockRepo.On("ExistsByUsername", mock.Anything, newUsername).Return(false, nil)
	mockRepo.On("UpdateUsername", mock.Anything, mockUserToUpdate.ID, newUsername).Return(gorm.ErrDuplicatedKey).Once()
	service := NewService(mockRepo)
	ctx := t.Context()
	// Act
	err := service.updateUsername(ctx, mockUserToUpdate.ID, newUsername)

	// Assert
	assert.Error(t, err)
	assert.ErrorIs(t, err, errorx.NewAppError(http.StatusConflict, ""))
	mockRepo.AssertExpectations(t)
}

func TestUpdateUsernameReturnsConflictErrorBecauseOfService(t *testing.T) {
	// Arrange
	const newUsername = "nuevousername"
	mockRepo := new(mockRepository)
	mockRepo.On("ExistsByUsername", mock.Anything, newUsername).Return(true, nil)
	service := NewService(mockRepo)
	ctx := t.Context()
	// Act
	err := service.updateUsername(ctx, mockUserToUpdate.ID, newUsername)

	// Assert
	assert.Error(t, err)
	assert.ErrorIs(t, err, errorx.NewAppError(http.StatusConflict, ""))
	mockRepo.AssertNotCalled(t, "UpdateUsername", mock.Anything, mock.Anything, mock.Anything)
	mockRepo.AssertExpectations(t)
}

func TestUpdateUsernameReturnsInternalError(t *testing.T) {
	// Arrange
	const newUsername = "nuevousername"
	mockRepo := new(mockRepository)
	mockRepo.On("ExistsByUsername", mock.Anything, newUsername).Return(false, nil)
	mockRepo.On("UpdateUsername", mock.Anything, mockUserToUpdate.ID, newUsername).Return(errors.New("internal error")).Once()
	service := NewService(mockRepo)
	ctx := t.Context()
	// Act
	err := service.updateUsername(ctx, mockUserToUpdate.ID, newUsername)

	// Assert
	assert.Error(t, err)
	assert.ErrorIs(t, err, errorx.InternalError)
	mockRepo.AssertExpectations(t)
}
func TestUpdateEmailUpdatesItSuccessfully(t *testing.T) {
	// Arrange
	const newEmail = "nuevoemail@outlook.com.ar"
	mockRepo := new(mockRepository)
	mockRepo.On("ExistsByEmail", mock.Anything, newEmail).Return(false, nil)
	mockRepo.On("UpdateEmail", mock.Anything, mockUserToUpdate.ID, newEmail).Return(nil).Once()
	service := NewService(mockRepo)
	ctx := t.Context()
	// Act
	err := service.updateEmail(ctx, mockUserToUpdate.ID, newEmail)

	// Assert
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestUpdateEmailReturnsNotFoundError(t *testing.T) {
	// Arrange
	const newEmail = "nuevoemail@outlook.com.ar"
	const unexistentID uint64 = 999
	mockRepo := new(mockRepository)
	mockRepo.On("ExistsByEmail", mock.Anything, newEmail).Return(false, nil)
	mockRepo.On("UpdateEmail", mock.Anything, unexistentID, newEmail).Return(gorm.ErrRecordNotFound).Once()
	service := NewService(mockRepo)
	ctx := t.Context()
	// Act
	err := service.updateEmail(ctx, unexistentID, newEmail)

	// Assert
	assert.Error(t, err)
	assert.ErrorIs(t, err, errorx.NewResourceNotFoundError(""))
	mockRepo.AssertExpectations(t)
}

func TestUpdateEmailReturnsConflictErrorBecauseOfGORM(t *testing.T) {
	// Arrange
	const newEmail = "nuevoemail@outlook.com.ar"
	mockRepo := new(mockRepository)
	mockRepo.On("ExistsByEmail", mock.Anything, newEmail).Return(false, nil)
	mockRepo.On("UpdateEmail", mock.Anything, mockUserToUpdate.ID, newEmail).Return(gorm.ErrDuplicatedKey).Once()
	service := NewService(mockRepo)
	ctx := t.Context()
	// Act
	err := service.updateEmail(ctx, mockUserToUpdate.ID, newEmail)

	// Assert
	assert.Error(t, err)
	assert.ErrorIs(t, err, errorx.NewAppError(http.StatusConflict, ""))
	mockRepo.AssertExpectations(t)
}

func TestUpdateEmailReturnsConflictErrorBecauseOfService(t *testing.T) {
	// Arrange
	const newEmail = "nuevoemail@outlook.com.ar"
	mockRepo := new(mockRepository)
	mockRepo.On("ExistsByEmail", mock.Anything, newEmail).Return(true, nil)
	service := NewService(mockRepo)
	ctx := t.Context()
	// Act
	err := service.updateEmail(ctx, mockUserToUpdate.ID, newEmail)

	// Assert
	assert.Error(t, err)
	assert.ErrorIs(t, err, errorx.NewAppError(http.StatusConflict, ""))
	mockRepo.AssertNotCalled(t, "UpdateEmail", mock.Anything, mock.Anything, mock.Anything)
	mockRepo.AssertExpectations(t)
}

func TestUpdateEmailReturnsInternalError(t *testing.T) {
	// Arrange
	const newEmail = "nuevoemail@outlook.com.ar"
	mockRepo := new(mockRepository)
	mockRepo.On("ExistsByEmail", mock.Anything, newEmail).Return(false, nil)
	mockRepo.On("UpdateEmail", mock.Anything, mockUserToUpdate.ID, newEmail).Return(errors.New("internal error")).Once()
	service := NewService(mockRepo)
	ctx := t.Context()
	// Act
	err := service.updateEmail(ctx, mockUserToUpdate.ID, newEmail)

	// Assert
	assert.Error(t, err)
	assert.ErrorIs(t, err, errorx.InternalError)
	mockRepo.AssertExpectations(t)
}
func TestUpdateRoleUpdatesItSuccessfully(t *testing.T) {
	// Arrange
	mockRepo := new(mockRepository)
	mockRepo.On("UpdateRole", mock.Anything, mockUserToUpdate.ID, role.ROLE_ADMIN).Return(nil).Once()
	service := NewService(mockRepo)
	ctx := t.Context()
	// Act
	err := service.updateRole(ctx, mockUserToUpdate.ID, role.ROLE_ADMIN)

	// Assert
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}
func TestUpdateRoleReturnsNotFoundError(t *testing.T) {
	// Arrange
	mockRepo := new(mockRepository)
	mockRepo.On("UpdateRole", mock.Anything, mockUserToUpdate.ID, role.ROLE_ADMIN).Return(gorm.ErrRecordNotFound).Once()
	service := NewService(mockRepo)
	ctx := t.Context()
	// Act
	err := service.updateRole(ctx, mockUserToUpdate.ID, role.ROLE_ADMIN)

	// Assert
	assert.Error(t, err)
	assert.ErrorIs(t, err, errorx.NewResourceNotFoundError(""))
	mockRepo.AssertExpectations(t)
}
func TestUpdateRoleReturnsInternalError(t *testing.T) {
	// Arrange
	mockRepo := new(mockRepository)
	mockRepo.On("UpdateRole", mock.Anything, mockUserToUpdate.ID, role.ROLE_ADMIN).Return(errors.New("internal error")).Once()
	service := NewService(mockRepo)
	ctx := t.Context()
	// Act
	err := service.updateRole(ctx, mockUserToUpdate.ID, role.ROLE_ADMIN)

	// Assert
	assert.Error(t, err)
	assert.ErrorIs(t, err, errorx.InternalError)
	mockRepo.AssertExpectations(t)
}

func TestDeleteUserByIDReturnsNoError(t *testing.T) {
	// Arrange
	mockRepo := new(mockRepository)
	mockRepo.On("DeleteByID", mock.Anything, uint64(1)).Return(nil).Once()
	service := NewService(mockRepo)
	ctx := t.Context()
	// Act
	err := service.deleteUserByID(ctx, 1)
	// Assert
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}
func TestDeleteUserByIDReturnsInternalError(t *testing.T) {
	// Arrange
	mockRepo := new(mockRepository)
	mockRepo.On("DeleteByID", mock.Anything, uint64(1)).Return(errors.New("")).Once()
	service := NewService(mockRepo)
	ctx := t.Context()
	// Act
	err := service.deleteUserByID(ctx, 1)
	// Assert
	assert.Error(t, err)
	assert.ErrorIs(t, err, errorx.InternalError)
	mockRepo.AssertExpectations(t)
}

func TestDeactivateUserReturnsNoError(t *testing.T) {
	// Arrange
	mockRepo := new(mockRepository)
	mockRepo.On("GetByID", mock.Anything, uint64(1)).
		Return(&User{ID: 1, State: "ACTIVE"}, nil).Once()
	mockRepo.On("DeactivateUser", mock.Anything, uint64(1)).Return(nil).Once()
	service := NewService(mockRepo)

	// Act
	err := service.deactivateUser(t.Context(), 1)

	// Assert
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestDeactivateUserReturnsNoErrorWhenAlreadyDeactivated(t *testing.T) {
	// Arrange
	mockRepo := new(mockRepository)
	mockRepo.On("GetByID", mock.Anything, uint64(1)).
		Return(&User{ID: 1, State: "INACTIVE"}, nil).Once()
	mockRepo.On("DeactivateUser", mock.Anything, uint64(1)).Return(nil).Once()
	service := NewService(mockRepo)

	// Act
	err := service.deactivateUser(t.Context(), 1)

	// Assert
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestDeactivateUserReturnsNotFoundError(t *testing.T) {
	// Arrange
	mockRepo := new(mockRepository)
	mockRepo.On("GetByID", mock.Anything, uint64(1)).Return(nil, gorm.ErrRecordNotFound).Once()
	service := NewService(mockRepo)

	// Act
	err := service.deactivateUser(t.Context(), 1)

	// Assert
	assert.ErrorIs(t, err, errorx.NewResourceNotFoundError(""))
	mockRepo.AssertExpectations(t)
}

func TestDeactivateUserReturnsConflictWhenUserIsBanned(t *testing.T) {
	// Arrange
	mockRepo := new(mockRepository)
	mockRepo.On("GetByID", mock.Anything, uint64(1)).
		Return(&User{ID: 1, State: "BANNED"}, nil).Once()
	service := NewService(mockRepo)

	// Act
	err := service.deactivateUser(t.Context(), 1)

	// Assert
	assert.ErrorIs(t, err, errorx.NewAppError(http.StatusConflict, ""))
	mockRepo.AssertExpectations(t)
}

func TestDeactivateUserReturnsInternalError(t *testing.T) {
	// Arrange
	mockRepo := new(mockRepository)
	mockRepo.On("GetByID", mock.Anything, uint64(1)).
		Return(&User{ID: 1, State: "ACTIVE"}, nil).Once()
	mockRepo.On("DeactivateUser", mock.Anything, uint64(1)).Return(errors.New("internal error")).Once()
	service := NewService(mockRepo)

	// Act
	err := service.deactivateUser(t.Context(), 1)

	// Assert
	assert.ErrorIs(t, err, errorx.InternalError)
	mockRepo.AssertExpectations(t)
}

func TestDeactivateUserReturnsInternalErrorWhenGetByIDFails(t *testing.T) {
	// Arrange
	mockRepo := new(mockRepository)
	mockRepo.On("GetByID", mock.Anything, uint64(1)).Return(nil, errors.New("internal error")).Once()
	service := NewService(mockRepo)

	// Act
	err := service.deactivateUser(t.Context(), 1)

	// Assert
	assert.ErrorIs(t, err, errorx.InternalError)
	mockRepo.AssertExpectations(t)
}

func TestReactivateUserReturnsNoError(t *testing.T) {
	// Arrange
	mockRepo := new(mockRepository)
	mockRepo.On("GetByID", mock.Anything, uint64(1)).
		Return(&User{ID: 1, State: "INACTIVE"}, nil).Once()
	mockRepo.On("ReactivateUser", mock.Anything, uint64(1)).Return(nil).Once()
	service := NewService(mockRepo)

	// Act
	err := service.reactivateUser(t.Context(), 1)

	// Assert
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestReactivateUserReturnsNoErrorWhenAlreadyActive(t *testing.T) {
	// Arrange
	mockRepo := new(mockRepository)
	mockRepo.On("GetByID", mock.Anything, uint64(1)).
		Return(&User{ID: 1, State: "ACTIVE"}, nil).Once()
	mockRepo.On("ReactivateUser", mock.Anything, uint64(1)).Return(nil).Once()
	service := NewService(mockRepo)

	// Act
	err := service.reactivateUser(t.Context(), 1)

	// Assert
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestReactivateUserReturnsNotFoundError(t *testing.T) {
	// Arrange
	mockRepo := new(mockRepository)
	mockRepo.On("GetByID", mock.Anything, uint64(1)).Return(nil, gorm.ErrRecordNotFound).Once()
	service := NewService(mockRepo)

	// Act
	err := service.reactivateUser(t.Context(), 1)

	// Assert
	assert.ErrorIs(t, err, errorx.NewResourceNotFoundError(""))
	mockRepo.AssertExpectations(t)
}

func TestReactivateUserReturnsConflictWhenUserIsBanned(t *testing.T) {
	// Arrange
	mockRepo := new(mockRepository)
	mockRepo.On("GetByID", mock.Anything, uint64(1)).
		Return(&User{ID: 1, State: "BANNED"}, nil).Once()
	service := NewService(mockRepo)

	// Act
	err := service.reactivateUser(t.Context(), 1)

	// Assert
	assert.ErrorIs(t, err, errorx.NewAppError(http.StatusConflict, ""))
	mockRepo.AssertExpectations(t)
}

func TestReactivateUserReturnsInternalError(t *testing.T) {
	// Arrange
	mockRepo := new(mockRepository)
	mockRepo.On("GetByID", mock.Anything, uint64(1)).
		Return(&User{ID: 1, State: "INACTIVE"}, nil).Once()
	mockRepo.On("ReactivateUser", mock.Anything, uint64(1)).Return(errors.New("internal error")).Once()
	service := NewService(mockRepo)

	// Act
	err := service.reactivateUser(t.Context(), 1)

	// Assert
	assert.ErrorIs(t, err, errorx.InternalError)
	mockRepo.AssertExpectations(t)
}

func TestReactivateUserReturnsInternalErrorWhenGetByIDFails(t *testing.T) {
	// Arrange
	mockRepo := new(mockRepository)
	mockRepo.On("GetByID", mock.Anything, uint64(1)).Return(nil, errors.New("internal error")).Once()
	service := NewService(mockRepo)

	// Act
	err := service.reactivateUser(t.Context(), 1)

	// Assert
	assert.ErrorIs(t, err, errorx.InternalError)
	mockRepo.AssertExpectations(t)
}

func TestBanUserReturnsNoError(t *testing.T) {
	// Arrange
	mockRepo := new(mockRepository)
	mockRepo.On("BanUser", mock.Anything, uint64(1)).Return(nil).Once()
	service := NewService(mockRepo)

	// Act
	err := service.banUser(t.Context(), 1)

	// Assert
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestBanUserReturnsNotFoundError(t *testing.T) {
	// Arrange
	mockRepo := new(mockRepository)
	mockRepo.On("BanUser", mock.Anything, uint64(1)).Return(gorm.ErrRecordNotFound).Once()
	service := NewService(mockRepo)

	// Act
	err := service.banUser(t.Context(), 1)

	// Assert
	assert.ErrorIs(t, err, errorx.NewResourceNotFoundError(""))
	mockRepo.AssertExpectations(t)
}

func TestBanUserReturnsInternalError(t *testing.T) {
	// Arrange
	mockRepo := new(mockRepository)
	mockRepo.On("BanUser", mock.Anything, uint64(1)).Return(errors.New("internal error")).Once()
	service := NewService(mockRepo)

	// Act
	err := service.banUser(t.Context(), 1)

	// Assert
	assert.ErrorIs(t, err, errorx.InternalError)
	mockRepo.AssertExpectations(t)
}
