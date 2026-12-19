package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"railkeeper/backend/internal/application"
	"railkeeper/backend/internal/credentials"
)

func TestNewPasswordCodePointsInSetup(t *testing.T) {
	setup := application.NewSetupService(testRouterDB(t))
	const code = "synthetic-local-setup-code-for-test"
	if _, err := setup.PrepareAuthorization(t.Context(), code); err != nil {
		t.Fatal(err)
	}
	router := NewRouter(Config{SetupService: setup})
	shortPassword := strings.Repeat("😀", 11)
	input := application.CreateAdminInput{
		Username: "admin", Email: "admin@example.test", SetupCode: code, Password: shortPassword,
	}
	body, err := json.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}
	path := "/api/v1/setup/admin"
	assertProblem(t, doJSON(t, router, http.MethodPost, path, string(body), nil, 400), 400, "weak_setup")

	input.Password += "é"
	body, err = json.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}
	doJSON(t, router, http.MethodPost, path, string(body), nil, 201)
}

func TestNewPasswordCodePointsAndLegacyLogin(t *testing.T) {
	f := newContractFixture(t)
	shortPassword := strings.Repeat("😀", 11)
	newUser := application.CreateUserInput{
		Username: "operator", Email: "operator@example.test", Roles: []string{"Viewer"}, Password: shortPassword,
	}
	assertProblem(t, f.call(t, "POST", "/api/v1/users", newUser), 400, "user_validation")
	newUser.Password += "é"
	created := f.call(t, "POST", "/api/v1/users", newUser)
	assertStatus(t, created, 201)
	id := responseID(t, created)
	path := "/api/v1/users/" + id

	// Simulate a stored password that met the former byte-count rule.
	hash, err := credentials.Hash(shortPassword)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.db.ExecContext(t.Context(), "UPDATE users SET password_hash=? WHERE id=?", hash, id); err != nil {
		t.Fatal(err)
	}
	newUser.Password = ""
	assertStatus(t, f.call(t, "PUT", path, newUser), 200)
	loginTestUser(t, f.router, newUser.Username, shortPassword)
	legacySession := loginRouteTestUser(t, f.auth, newUser.Username, shortPassword)

	change := application.ChangePasswordInput{CurrentPassword: shortPassword, NewPassword: shortPassword}
	changePath := "/api/v1/auth/password"
	assertProblem(t, authedJSONRequest(t, f.router, legacySession, "PUT", changePath, change, true), 400, "weak_password")
	change.NewPassword += "ä"
	assertStatus(t, authedJSONRequest(t, f.router, legacySession, "PUT", changePath, change, true), 204)
	loginTestUser(t, f.router, newUser.Username, change.NewPassword)

	newUser.Password = shortPassword
	assertProblem(t, f.call(t, "PUT", path, newUser), 400, "user_validation")
	newUser.Password += "界"
	assertStatus(t, f.call(t, "PUT", path, newUser), 200)
	loginTestUser(t, f.router, newUser.Username, newUser.Password)

	reset, err := f.auth.RequestPasswordReset(t.Context(), application.PasswordResetRequestInput{Email: newUser.Email})
	if err != nil || reset.ResetToken == "" {
		t.Fatalf("issue reset token: %v", err)
	}
	confirm := application.PasswordResetConfirmInput{Token: reset.ResetToken, NewPassword: shortPassword}
	body, err := json.Marshal(confirm)
	if err != nil {
		t.Fatal(err)
	}
	confirmPath := "/api/v1/auth/password-reset/confirm"
	assertProblem(t, doJSON(t, f.router, "POST", confirmPath, string(body), nil, 400), 400, "invalid_password_reset")
	confirm.NewPassword += "ß"
	body, err = json.Marshal(confirm)
	if err != nil {
		t.Fatal(err)
	}
	doJSON(t, f.router, "POST", confirmPath, string(body), nil, 204)
	loginTestUser(t, f.router, newUser.Username, confirm.NewPassword)
}
