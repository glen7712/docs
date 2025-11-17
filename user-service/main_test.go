package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRegisterHandler(t *testing.T) {
	// Note: This is a very basic test and does not mock the database.
	// In a real-world scenario, you would use a library like sqlmock to mock the database.
	t.Skip("Skipping test that requires a database connection")

	user := &User{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "password",
	}
	body, _ := json.Marshal(user)

	req, err := http.NewRequest("POST", "/users/register", bytes.NewBuffer(body))
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(registerHandler)

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusCreated)
	}

	var createdUser User
	if err := json.NewDecoder(rr.Body).Decode(&createdUser); err != nil {
		t.Errorf("could not decode response: %v", err)
	}

	if createdUser.Username != user.Username {
		t.Errorf("handler returned unexpected body: got %v want %v",
			createdUser.Username, user.Username)
	}
}
