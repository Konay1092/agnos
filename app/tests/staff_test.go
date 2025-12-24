package tests

import (
	"testing"

	"agnos/models"
)

func TestStaffModel(t *testing.T) {
	s := models.Staff{
		Username: "admin",
	}

	if s.Username == "" {
		t.Fatalf("username should not be empty")
	}
}
