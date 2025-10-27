package handlers

import (
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/yourname/fitspine-api/internal/database"
	"github.com/yourname/fitspine-api/internal/models"
	"gorm.io/gorm"
)

type WorkoutHandler struct {
	DB *gorm.DB
}

type CreateWorkoutPlanRequest struct {
	Name        string `json:"name" validate:"required"`
	Description string `json:"description"`
	Duration    int    `json:"duration" validate:"required,min=1"`
	Difficulty  string `json:"difficulty" validate:"required"`
}

type CreateWorkoutRequest struct {
	WorkoutPlanID uint   `json:"workout_plan_id" validate:"required"`
	Name          string `json:"name" validate:"required"`
	Description   string `json:"description"`
	DayOfWeek     int    `json:"day_of_week" validate:"required,min=1,max=7"`
	Order         int    `json:"order"`
}

type AddExerciseToWorkoutRequest struct {
	ExerciseID uint     `json:"exercise_id" validate:"required"`
	Sets       int      `json:"sets" validate:"required,min=1"`
	Reps       string   `json:"reps" validate:"required"`
	Weight     *float64 `json:"weight"`
	RestTime   int      `json:"rest_time"`
	Notes      string   `json:"notes"`
	Order      int      `json:"order"`
}

func (h *WorkoutHandler) GetWorkoutPlans(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(uint)

	var workoutPlans []models.WorkoutPlan
	if err := database.DB.Where("user_id = ?", userID).Preload("Workouts.Exercises.Exercise").Find(&workoutPlans).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to fetch workout plans",
		})
	}

	return c.JSON(workoutPlans)
}

func (h *WorkoutHandler) CreateWorkoutPlan(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(uint)

	var req CreateWorkoutPlanRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	workoutPlan := models.WorkoutPlan{
		UserID:      userID,
		Name:        req.Name,
		Description: req.Description,
		Duration:    req.Duration,
		Difficulty:  req.Difficulty,
		IsActive:    true,
	}

	if err := database.DB.Create(&workoutPlan).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to create workout plan",
		})
	}

	return c.Status(201).JSON(workoutPlan)
}

func (h *WorkoutHandler) GetWorkoutPlan(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(uint)
	planID, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid workout plan ID",
		})
	}

	var workoutPlan models.WorkoutPlan
	if err := database.DB.Where("id = ? AND user_id = ?", planID, userID).Preload("Workouts.Exercises.Exercise").First(&workoutPlan).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{
			"error": "Workout plan not found",
		})
	}

	return c.JSON(workoutPlan)
}

func (h *WorkoutHandler) CreateWorkout(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(uint)

	var req CreateWorkoutRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// Verify workout plan belongs to user
	var workoutPlan models.WorkoutPlan
	if err := database.DB.Where("id = ? AND user_id = ?", req.WorkoutPlanID, userID).First(&workoutPlan).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{
			"error": "Workout plan not found",
		})
	}

	workout := models.Workout{
		WorkoutPlanID: req.WorkoutPlanID,
		Name:          req.Name,
		Description:   req.Description,
		DayOfWeek:     req.DayOfWeek,
		Order:         req.Order,
	}

	if err := database.DB.Create(&workout).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to create workout",
		})
	}

	return c.Status(201).JSON(workout)
}

func (h *WorkoutHandler) AddExerciseToWorkout(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(uint)
	workoutID, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid workout ID",
		})
	}

	var req AddExerciseToWorkoutRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// Verify workout belongs to user
	var workout models.Workout
	if err := database.DB.Joins("JOIN workout_plans ON workouts.workout_plan_id = workout_plans.id").
		Where("workouts.id = ? AND workout_plans.user_id = ?", workoutID, userID).First(&workout).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{
			"error": "Workout not found",
		})
	}

	workoutExercise := models.WorkoutExercise{
		WorkoutID:  uint(workoutID),
		ExerciseID: req.ExerciseID,
		Sets:       req.Sets,
		Reps:       req.Reps,
		Weight:     req.Weight,
		RestTime:   req.RestTime,
		Notes:      req.Notes,
		Order:      req.Order,
	}

	if err := database.DB.Create(&workoutExercise).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to add exercise to workout",
		})
	}

	return c.Status(201).JSON(workoutExercise)
}

func (h *WorkoutHandler) StartWorkoutSession(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(uint)
	workoutID, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid workout ID",
		})
	}

	// Verify workout belongs to user
	var workout models.Workout
	if err := database.DB.Joins("JOIN workout_plans ON workouts.workout_plan_id = workout_plans.id").
		Where("workouts.id = ? AND workout_plans.user_id = ?", workoutID, userID).First(&workout).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{
			"error": "Workout not found",
		})
	}

	session := models.WorkoutSession{
		UserID:    userID,
		WorkoutID: uint(workoutID),
		StartedAt: time.Now(),
	}

	if err := database.DB.Create(&session).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to start workout session",
		})
	}

	return c.Status(201).JSON(session)
}

func (h *WorkoutHandler) CompleteWorkoutSession(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(uint)
	sessionID, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid session ID",
		})
	}

	var session models.WorkoutSession
	if err := database.DB.Where("id = ? AND user_id = ?", sessionID, userID).First(&session).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{
			"error": "Workout session not found",
		})
	}

	now := time.Now()
	session.CompletedAt = &now

	if err := database.DB.Save(&session).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to complete workout session",
		})
	}

	return c.JSON(session)
}

func (h *WorkoutHandler) GetWorkoutHistory(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(uint)

	var sessions []models.WorkoutSession
	if err := database.DB.Where("user_id = ?", userID).Preload("Workout").Order("started_at DESC").Find(&sessions).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to fetch workout history",
		})
	}

	return c.JSON(sessions)
}
