package user

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/golang-api-template/internal/errorx"
	"github.com/golang-api-template/internal/testx"
	"gorm.io/gorm"
)

type mockRepoStruct struct {
	mockUser  *User
	mockError error

	GetByIDCalls uint
}

func (r *mockRepoStruct) GetByID(ctx context.Context, id uint64) (*User, error) {
	r.GetByIDCalls++
	return r.mockUser, r.mockError
}

func (r *mockRepoStruct) SaveUser(ctx context.Context, user *User) error { return r.mockError }

func TestGetPublicInfoByIdReturnsExistingUserPublicInfo(t *testing.T) {
	// Arrange
	mockId, mockUsername, mockEmail, mockPHash, mockRole, mockCAt, mockUAt :=
		uint64(1), "pedro", "pedrito@gmail.com", "jd9s8afj298", ROLE_ADMIN,
		time.Date(2020, 11, 10, 2, 41, 1, 0, time.UTC),
		time.Date(2022, 11, 10, 2, 41, 1, 0, time.UTC)
	mockRepo := &mockRepoStruct{
		mockUser: &User{
			Id:           mockId,
			Username:     mockUsername,
			Email:        mockEmail,
			PasswordHash: mockPHash,
			Role:         mockRole,
			CreatedAt:    mockCAt,
			UpdatedAt:    mockUAt,
		},
	}
	service := NewService(mockRepo)

	// Act
	user, err := service.getPublicInfoByID(t.Context(), 1)

	// Assert
	if err != nil {
		t.Fatalf("No se esperaba un error, y se obtuvo %v", err.Error())
	}
	testx.AssertNotNil(t, "user", user)

	testx.AssertEquals(t, "id", mockId, user.Id)
	testx.AssertEquals(t, "username", mockUsername, user.Username)
	testx.AssertEquals(t, "email", mockEmail, user.Email)
	testx.AssertEquals(t, "passwordHash", mockPHash, user.PasswordHash)
	testx.AssertEquals(t, "Role", mockRole, user.Role)
	testx.AssertEquals(t, "createdAt", mockCAt, user.CreatedAt)
	testx.AssertEquals(t, "updatedAt", mockUAt, user.UpdatedAt)
	testx.AssertCalls(t, "r.GetById", 1, mockRepo.GetByIDCalls)
	// Fijarse cuantas veces se ejecuta una función
}

func TestGetPublicInfoByIdThrowsNotFoundError(t *testing.T) {
	// Arrange
	mockRepo := &mockRepoStruct{mockError: gorm.ErrRecordNotFound}
	service := NewService(mockRepo)

	// Act
	user, err := service.getPublicInfoByID(t.Context(), 3)

	// Assert
	testx.AssertNil(t, "user", user)
	if !errors.Is(err, errorx.NewResourceNotFoundError("")) {
		t.Fatalf("Se esperaba un error %v y se encontró %v", errorx.NewResourceNotFoundError("Usuario no encontrado"), err.Error())
	}
	testx.AssertCalls(t, "GetById", 1, mockRepo.GetByIDCalls)
}
