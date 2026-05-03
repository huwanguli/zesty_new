package model

import "time"

type TestSuite struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"size:255;not null" json:"name"`
	Description string    `gorm:"type:text" json:"description"`
	FailFast    bool      `gorm:"not null;default:false" json:"fail_fast"`
	UserID      uint      `gorm:"not null;index" json:"user_id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Cases       []SuiteCase `gorm:"foreignKey:SuiteID" json:"cases,omitempty"`
}

type SuiteCase struct {
	ID        uint `gorm:"primaryKey" json:"id"`
	SuiteID   uint `gorm:"not null;uniqueIndex:idx_suite_case" json:"suite_id"`
	CaseID    uint `gorm:"not null;uniqueIndex:idx_suite_case" json:"case_id"`
	SortOrder int  `gorm:"not null;default:0" json:"sort_order"`
	CaseItem  *TestCase `gorm:"foreignKey:CaseID" json:"case,omitempty"`
}
