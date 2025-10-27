package models

import (
	"time"

	"gorm.io/gorm"
)

type WorkoutPlan struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	UserID      uint           `json:"user_id" gorm:"not null"`
	Name        string         `json:"name" gorm:"not null"`
	Description string         `json:"description"`
	Duration    int            `json:"duration"` // in weeks
	Difficulty  string         `json:"difficulty" gorm:"not null"` // beginner, intermediate, advanced
	IsActive    bool           `json:"is_active" gorm:"default:true"`
	Workouts    []Workout      `json:"workouts" gorm:"foreignKey:WorkoutPlanID"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

type Workout struct {
	ID           uint           `json:"id" gorm:"primaryKey"`
	WorkoutPlanID uint          `json:"workout_plan_id" gorm:"not null"`
	Name         string         `json:"name" gorm:"not null"`
	Description  string         `json:"description"`
	DayOfWeek    int            `json:"day_of_week"` // 1-7 (Monday-Sunday)
	Order        int            `json:"order"`
	Exercises    []WorkoutExercise `json:"exercises" gorm:"foreignKey:WorkoutID"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`
}

type WorkoutExercise struct {
	ID         uint           `json:"id" gorm:"primaryKey"`
	WorkoutID  uint           `json:"workout_id" gorm:"not null"`
	ExerciseID uint           `json:"exercise_id" gorm:"not null"`
	Sets       int            `json:"sets"`
	Reps       string         `json:"reps"` // e.g., "8-12", "30 seconds", "1 minute"
	Weight     *float64       `json:"weight"` // in kg
	RestTime   int            `json:"rest_time"` // in seconds
	Notes      string         `json:"notes"`
	Order      int            `json:"order"`
	Exercise   Exercise       `json:"exercise" gorm:"foreignKey:ExerciseID"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `json:"-" gorm:"index"`
}

type WorkoutSession struct {
	ID         uint           `json:"id" gorm:"primaryKey"`
	UserID     uint           `json:"user_id" gorm:"not null"`
	WorkoutID  uint           `json:"workout_id" gorm:"not null"`
	StartedAt  time.Time      `json:"started_at"`
	CompletedAt *time.Time    `json:"completed_at"`
	Notes      string         `json:"notes"`
	Exercises  []WorkoutSessionExercise `json:"exercises" gorm:"foreignKey:WorkoutSessionID"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `json:"-" gorm:"index"`
}

type WorkoutSessionExercise struct {
	ID               uint           `json:"id" gorm:"primaryKey"`
	WorkoutSessionID uint           `json:"workout_session_id" gorm:"not null"`
	ExerciseID       uint           `json:"exercise_id" gorm:"not null"`
	SetsCompleted    int            `json:"sets_completed"`
	RepsCompleted    string         `json:"reps_completed"`
	WeightUsed       *float64      `json:"weight_used"`
	Notes            string         `json:"notes"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `json:"-" gorm:"index"`
}
