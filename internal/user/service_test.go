package user

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/golang-api-template/internal/errorx"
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
	AssertNotNil(t, "user", user)

	AssertEquals(t, "id", mockId, user.Id)
	AssertEquals(t, "username", mockUsername, user.Username)
	AssertEquals(t, "email", mockEmail, user.Email)
	AssertEquals(t, "passwordHash", mockPHash, user.PasswordHash)
	AssertEquals(t, "Role", mockRole, user.Role)
	AssertEquals(t, "createdAt", mockCAt, user.CreatedAt)
	AssertEquals(t, "updatedAt", mockUAt, user.UpdatedAt)
	AssertCalls(t, "r.GetById", 1, mockRepo.GetByIDCalls)
	// Fijarse cuantas veces se ejecuta una función
}

func TestGetPublicInfoByIdThrowsNotFoundError(t *testing.T) {
	// Arrange
	mockRepo := &mockRepoStruct{mockError: gorm.ErrRecordNotFound}
	service := NewService(mockRepo)

	// Act
	user, err := service.getPublicInfoByID(t.Context(), 3)

	// Assert
	AssertNil(t, "user", user)
	if !errors.Is(err, errorx.NewResourceNotFoundError("")) {
		t.Fatalf("Se esperaba un error %v y se encontró %v", errorx.NewResourceNotFoundError("Usuario no encontrado"), err.Error())
	}
	AssertCalls(t, "GetById", 1, mockRepo.GetByIDCalls)
}

func AssertNil[T any](t *testing.T, fieldName string, received *T) {
	t.Helper()
	if received != nil {
		t.Fatalf("Se esperaba que %s fuera nil y no lo es", fieldName)
	}
}

func AssertNotNil[T any](t *testing.T, fieldName string, received *T) {
	t.Helper()
	if received == nil {
		t.Fatalf("Se esperaba un %s y se obtuvo nil", fieldName)
	}
}

func AssertEquals[T comparable](t *testing.T, fieldName string, expected, received T) {
	t.Helper()
	if expected != received {
		t.Fatalf("%s devuelto no esperado, debía dar %v y dió %v", fieldName, expected, received)
	}
}

func AssertCalls(t *testing.T, funcName string, expected uint, called uint) {
	t.Helper()
	if expected != called {
		t.Fatalf("%s debería haberse llamado %v veces, pero se llamó %v veces", funcName, expected, called)
	}
}
