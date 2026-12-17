package testx

import (
	"testing"
)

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
