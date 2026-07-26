package models

import (
	"time"

	"gorm.io/gorm"
)

type Exercise struct {
	ID                    uint                   `json:"id" gorm:"primaryKey"`
	Name                  string                 `json:"name" gorm:"not null"`
	Description           string                 `json:"description"`
	Category              string                 `json:"category" gorm:"not null"` // strength, cardio, flexibility, core
	MuscleGroups          []string               `json:"muscle_groups" gorm:"type:text[]"`
	Equipment             string                 `json:"equipment"`                  // bodyweight, dumbbells, resistance_bands, etc.
	Difficulty            string                 `json:"difficulty" gorm:"not null"` // beginner, intermediate, advanced
	Instructions          string                 `json:"instructions"`
	VideoURL              string                 `json:"video_url"`
	ImageURL              string                 `json:"image_url"`
	BackIssueRestrictions []BackIssueRestriction `json:"back_issue_restrictions" gorm:"foreignKey:ExerciseID"`
	IsBackFriendly        bool                   `json:"is_back_friendly" gorm:"default:true"`
	CreatedAt             time.Time              `json:"created_at"`
	UpdatedAt             time.Time              `json:"updated_at"`
	DeletedAt             gorm.DeletedAt         `json:"-" gorm:"index"`
}

type BackIssueRestriction struct {
	ID           uint           `json:"id" gorm:"primaryKey"`
	ExerciseID   uint           `json:"exercise_id" gorm:"not null"`
	IssueType    string         `json:"issue_type" gorm:"not null"` // l5_s1_disc, sciatica, general_back_pain
	Severity     string         `json:"severity" gorm:"not null"`   // mild, moderate, severe
	IsRestricted bool           `json:"is_restricted" gorm:"default:false"`
	Notes        string         `json:"notes"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`
}
