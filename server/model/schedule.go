package model

import "time"

type Schedule struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	Name       string    `gorm:"size:255;not null" json:"name"`
	CronExpr   string    `gorm:"size:64;not null" json:"cron_expr"`
	TargetType string    `gorm:"size:16;not null" json:"target_type"` // case / suite
	TargetID   uint      `gorm:"not null" json:"target_id"`
	Enabled    bool      `gorm:"not null;default:true" json:"enabled"`
	UserID     uint      `gorm:"not null;index" json:"user_id"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
