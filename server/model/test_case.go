package model

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

type JSONMap map[string]interface{}

func (j JSONMap) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

func (j *JSONMap) Scan(v interface{}) error {
	if v == nil {
		return nil
	}
	return json.Unmarshal(v.([]byte), j)
}

type JSONArray []interface{}

func (j JSONArray) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

func (j *JSONArray) Scan(v interface{}) error {
	if v == nil {
		return nil
	}
	return json.Unmarshal(v.([]byte), j)
}

type JSONStringArray []string

func (j JSONStringArray) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

func (j *JSONStringArray) Scan(v interface{}) error {
	if v == nil {
		return nil
	}
	return json.Unmarshal(v.([]byte), j)
}

type TestCase struct {
	ID            uint            `gorm:"primaryKey" json:"id"`
	CaseKey       string          `gorm:"size:128;uniqueIndex;not null" json:"case_key"`
	Name          string          `gorm:"size:255;not null" json:"name"`
	Description   string          `gorm:"type:text" json:"description"`
	BaseURL       string          `gorm:"size:512;not null;default:http://localhost" json:"base_url"`
	Protocol      string          `gorm:"size:16;default:http" json:"protocol"`
	Method        string          `gorm:"size:16;not null" json:"method"`
	Path          string          `gorm:"size:512;not null" json:"path"`
	Headers       JSONMap         `gorm:"type:json" json:"headers"`
	Body          JSONMap         `gorm:"type:json" json:"body"`
	BodyType      string          `gorm:"size:16;default:json" json:"body_type"`
	Variables     JSONMap         `gorm:"type:json" json:"variables"`
	ValidateRules JSONArray        `gorm:"type:json;not null" json:"validate_rules"`
	ExtractRules  JSONMap         `gorm:"type:json" json:"extract_rules"`
	Needs         JSONStringArray `gorm:"type:json" json:"needs"`
	UserID        uint            `gorm:"not null;index" json:"user_id"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
}
