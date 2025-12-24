package models

import (
	"time"

	"github.com/google/uuid"
)

type Hospital struct{
	ID uuid.UUID `gorm:"type:uuid;primaryKey"`;
	Name string;
	CreatedAt time.Time
	UpdatedAt time.Time
}