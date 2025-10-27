// package models

// import (
// 	"time"

// 	"gorm.io/gorm"
// )

// type User struct {
// 	ID                uint           `json:"id" gorm:"primaryKey"`
// 	Email             string         `json:"email" gorm:"uniqueIndex;not null"`
// 	Password          string         `json:"-" gorm:"not null"`
// 	FirstName         string         `json:"first_name" gorm:"not null"`
// 	LastName          string         `json:"last_name" gorm:"not null"`
// 	DateOfBirth       *time.Time     `json:"date_of_birth"`
// 	Height            *float64       `json:"height"` // in cm
// 	Weight            *float64       `json:"weight"` // in kg
// 	FitnessLevel      string         `json:"fitness_level" gorm:"default:'beginner'"` // beginner, intermediate, advanced
// 	BackIssues        []BackIssue    `json:"back_issues" gorm:"foreignKey:UserID"`
// 	WorkoutPlans      []WorkoutPlan  `json:"workout_plans" gorm:"foreignKey:UserID"`
// 	CreatedAt         time.Time      `json:"created_at"`
// 	UpdatedAt         time.Time      `json:"updated_at"`
// 	DeletedAt         gorm.DeletedAt `json:"-" gorm:"index"`
// }

// type BackIssue struct {
// 	ID          uint           `json:"id" gorm:"primaryKey"`
// 	UserID      uint           `json:"user_id" gorm:"not null"`
// 	IssueType   string         `json:"issue_type" gorm:"not null"` // l5_s1_disc, sciatica, general_back_pain
// 	Severity    string         `json:"severity" gorm:"not null"`   // mild, moderate, severe
// 	Description string         `json:"description"`
// 	IsActive    bool           `json:"is_active" gorm:"default:true"`
// 	CreatedAt   time.Time      `json:"created_at"`
// 	UpdatedAt   time.Time      `json:"updated_at"`
// 	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
// }

package models

import (
	"time"

	"github.com/lib/pq"
	"gorm.io/gorm"
)

/* =========================
   Enumerations (string-based)
   ========================= */

const (
	// Gender
	GenderMale   = "male"
	GenderFemale = "female"
	GenderOther  = "other"

	// Training Experience
	ExperienceBeginner     = "beginner"
	ExperienceIntermediate = "intermediate"
	ExperienceAdvanced     = "advanced"

	// Back pain type
	BackPainL5S1     = "l5_s1"
	BackPainSciatica = "sciatica"
	BackPainGeneral  = "general_lower_back"

	// Pain point
	PainPointLeg   = "leg"
	PainPointSpine = "spine"
)

/* =========================
   User
   ========================= */

type User struct {
	ID        uint   `json:"id" gorm:"primaryKey"`
	Email     string `json:"email" gorm:"uniqueIndex;not null"`
	Password  string `json:"-" gorm:"not null"`
	FirstName string `json:"first_name" gorm:"not null"`
	LastName  string `json:"last_name" gorm:"not null"`

	// Personal profile
	DateOfBirth    *time.Time `json:"date_of_birth"`
	Gender         *string    `json:"gender" gorm:"type:varchar(12);check:gender IN ('male','female','other')"`
	Height         *float64   `json:"height"`           // cm
	CurrentWeight  *float64   `json:"current_weight"`   // kg
	GoalWeight     *float64   `json:"goal_weight"`      // kg (optional)
	BodyFatPercent *float64   `json:"body_fat_percent"` // % (optional)

	// Training profile

	// Back pain assessments (history-friendly)
	TrainingExperience string `json:"training_experience" gorm:"type:varchar(16);not null;default:'beginner';check:training_experience IN ('beginner','intermediate','advanced')"`

	TrainingFrequency uint8 `json:"training_frequency" gorm:"not null;default:3;check:training_frequency >= 2 AND training_frequency <= 5"`

	BackAssessments []BackAssessment `json:"back_assessments" gorm:"foreignKey:UserID"`

	// Plans (unchanged)
	WorkoutPlans []WorkoutPlan `json:"workout_plans" gorm:"foreignKey:UserID"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

/* =========================
   BackAssessment (replaces BackIssue)
   ========================= */

type BackAssessment struct {
	ID     uint `json:"id" gorm:"primaryKey"`
	UserID uint `json:"user_id" gorm:"not null;index"`

	// Pain profile (Back Pain Type is optional per your note)
	BackPainType *string `json:"back_pain_type" gorm:"type:varchar(32);check:back_pain_type IN ('l5_s1','sciatica','general_lower_back')"`

	// 0–10 scale (nullable so users can skip in MVP)
	PainLevel *int16 `json:"pain_level" gorm:"check:pain_level >= 0 AND pain_level <= 10"`

	// Main pain point: leg or spine
	PainPoint *string `json:"pain_point" gorm:"type:varchar(16);check:pain_point IN ('leg','spine')"`

	// What triggers pain (squats, deadlifts, running, sitting, etc.)
	// Stored as Postgres text[]; requires github.com/lib/pq
	Triggers pq.StringArray `json:"triggers" gorm:"type:text[]"`

	// Specific movement screeners
	CanSquatPainFree *bool `json:"can_squat_pain_free"`

	// Keep active flag so you can maintain history
	IsActive  bool           `json:"is_active" gorm:"default:true"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

/* =========================
   WorkoutPlan (placeholder)
   ========================= */

// Keep your existing fields here; adding a minimal stub so file compiles.
// Replace with your real fields.
