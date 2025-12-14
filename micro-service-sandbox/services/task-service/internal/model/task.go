package model

import (
	"time"
)

type Task struct {
	ID        string    `gorm:"primaryKey;type:uuid"`
	Name      string    `gorm:"not null"`
	UserID    string    `gorm:"not null;index"`
	Status    string    `gorm:"not null;default:'pending'"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}

type User struct {
	ID       string `gorm:"primaryKey;type:uuid"`
	Name     string `gorm:"not null"`
	IsActive bool   `gorm:"not null;default:true"`
}
