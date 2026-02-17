package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserRole string

const (
	RoleCustomer UserRole = "CUSTOMER"
	RoleAdmin    UserRole = "ADMIN"
)

type User struct {
	ID                uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Email             string    `gorm:"type:varchar(100);uniqueIndex;not null"`
	PasswordHash      string    `gorm:"type:varchar(255);not null"`
	FullName          string    `gorm:"type:varchar(100);not null"`
	Phone             string    `gorm:"type:varchar(20)"`
	Role              UserRole  `gorm:"type:varchar(20);default:'CUSTOMER';check:role IN ('CUSTOMER', 'ADMIN')"`
	IsActive          bool      `gorm:"default:true"`
	IsEmailVerified   bool      `gorm:"default:false"`
	VerificationToken string    `gorm:"type:varchar(255)"`
	CreatedAt         time.Time
	UpdatedAt         time.Time

	DeletedAt gorm.DeletedAt `gorm:"index"`
}
