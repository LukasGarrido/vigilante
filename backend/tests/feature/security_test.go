package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/tests"
)

func TestRegistrationAttemptsAreLimited(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"ALLOW_REGISTRATION": "true"}))
	taken := client.Create(factories.User)
	probe := map[string]any{"name": "Ana", "email": taken.Email, "password": "password123", "password_confirmation": "password123"}
	form := map[string]any{"name": "Ana", "email": "ana@example.com", "password": "password123", "password_confirmation": "password123"}

	// A successful sign up counts too, and logging in does not open a new count.
	client.PostJSON("/api/users", form).AssertNoContent()
	for range 4 {
		client.PostJSON("/api/users", probe).AssertUnprocessable()
	}
	client.PostJSON("/api/users", probe).AssertUnprocessable().
		AssertJSONPath("errors.email.0", "Demasiados intentos. Espera un minuto.")

	client.Travel(2 * time.Minute)
	form["email"] = "eva@example.com"
	client.PostJSON("/api/users", form).AssertNoContent()
}

func TestSessionAnswersAreNotStored(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.GetJSON("/api/session").AssertOK().AssertHeader("Cache-Control", "private, no-store")
	client.ActingAs(&user).GetJSON("/api/sites").AssertOK().AssertHeader("Cache-Control", "private, no-store")
}
