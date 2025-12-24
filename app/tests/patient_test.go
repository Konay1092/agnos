package tests

import (
	"testing"

	"agnos/models"

	"github.com/google/uuid"
)

func TestPatientModel(t *testing.T) {
	p := models.Patient{
		ID:         uuid.New(),
		HospitalID: uuid.New(),

		PatientHN: "HN0001",

		FirstNameTH: "สมชาย",
		LastNameTH:  "ใจดี",

		FirstNameEN: "Somchai",
		LastNameEN:  "Jaidee",

		NationalID: "1234567890123",
		Gender:     "M",
	}

	if p.FirstNameEN != "Somchai" {
		t.Fatalf("expected FirstNameEN to be Somchai")
	}

	if p.Gender != "M" {
		t.Fatalf("expected gender M")
	}

	if p.HospitalID == uuid.Nil {
		t.Fatalf("hospital_id must not be nil")
	}
}
