package models

import (
	"time"

	"github.com/google/uuid"
)

type Patient struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey"`

	HospitalID uuid.UUID `gorm:"type:uuid;index;not null"`

	PatientHN string `gorm:"type:varchar(50);index"`

	FirstNameTH  string `gorm:"type:varchar(100)"`
	MiddleNameTH string `gorm:"type:varchar(100)"`
	LastNameTH   string `gorm:"type:varchar(100)"`

	FirstNameEN  string `gorm:"type:varchar(100)"`
	MiddleNameEN string `gorm:"type:varchar(100)"`
	LastNameEN   string `gorm:"type:varchar(100)"`

	DateOfBirth time.Time

	NationalID string `gorm:"type:varchar(50);index"`
	PassportID string `gorm:"type:varchar(50);index"`

	PhoneNumber string `gorm:"type:varchar(30)"`
	Email       string `gorm:"type:varchar(100)"`

	Gender string `gorm:"type:varchar(1)"`

	CreatedAt time.Time
	UpdatedAt time.Time
}
