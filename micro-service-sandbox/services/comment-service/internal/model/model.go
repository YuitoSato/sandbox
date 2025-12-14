package model

import "time"

type Comment struct {
	ID        string `gorm:"primaryKey"`
	UserID    string `gorm:"index"`
	TaskID    string `gorm:"index"`
	Content   string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type User struct {
	ID       string `gorm:"primaryKey"`
	Name     string
	IsActive bool   `gorm:"not null;default:true"`
}

type Task struct {
	ID   string `gorm:"primaryKey"`
	Name string
}
