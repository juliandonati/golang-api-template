package user

import (
	"context"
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

func TestGetPublicInfoByIdReturnsExistingUserPublicInfo(t *testing.T) {
	// Arrange
	mockId, mockUsername, mockEmail, mockPHash, mockRole, mockCAt, mockUAt :=
		uint64(1), "pedro", "pedrito@gmail.com", "jd9s8afj298", role.ROLE_ADMIN,
		time.Date(2020, 11, 10, 2, 41, 1, 0, time.UTC),
		time.Date(2022, 11, 10, 2, 41, 1, 0, time.UTC)
	mockUser := &User{
		Id:        mockId,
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
	user, err := service.getPublicInfoByID(t.Context(), uint64(1))

	// Assert
	require.NoError(t, err)
	assert.NotNil(t, user, "User es NIL y no debía serlo")

	assert.Equal(t, mockId, user.Id, "El id del usuario debía ser %d pero es %d", mockId, user.Id)
	assert.Equal(t, mockUsername, user.Username, "El username del usuario debía ser %s pero es %s", mockUsername, user.Username)
	assert.Equal(t, mockEmail, user.Email, "El email del usuario debía ser %s pero es %s", mockEmail, user.Email)
	assert.Equal(t, mockPHash, user.Password, "El passwordHash del usuario debía ser %s pero es %s", mockPHash, user.Password)
	assert.Equal(t, mockRole, user.Role, "El role del usuario debía ser %s pero es %s", mockRole, user.Role)
	assert.Equal(t, mockCAt, user.CreatedAt, "El createdAt del usuario debía ser %v pero es %v", mockCAt, user.CreatedAt)
	assert.Equal(t, mockUAt, user.UpdatedAt, "El updatedAt del usuario debía ser %v pero es %v", mockUAt, user.UpdatedAt)
	// Fijarse cuantas veces se ejecuta una función
}

func TestGetPublicInfoByIdThrowsNotFoundError(t *testing.T) {
	// Arrange
	mockRepo := new(mockRepository)
	mockRepo.On("GetByID", mock.Anything, uint64(3)).Return(nil, gorm.ErrRecordNotFound).Once()
	service := NewService(mockRepo)

	// Act
	user, err := service.getPublicInfoByID(t.Context(), uint64(3))

	// Assert
	assert.Nil(t, user, "User debería ser NIL y no lo es")
	require.ErrorIs(t, err, errorx.NewResourceNotFoundError(""))
}
