package models

import (
	"time"

	"github.com/google/uuid"
)
type Staff struct{
	ID uuid.UUID `gorm:"type:uuid;primaryKey"`;
	Username string;
	PasswordHash string;
	HospitalID uuid.UUID;
	CreatedAt time.Time
	UpdatedAt time.Time
}