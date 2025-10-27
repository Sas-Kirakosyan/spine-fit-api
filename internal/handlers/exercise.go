package handlers

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/yourname/fitspine-api/internal/database"
	"github.com/yourname/fitspine-api/internal/models"
	"gorm.io/gorm"
)

type ExerciseHandler struct {
	DB *gorm.DB
}

type ExerciseFilter struct {
	Category     string `query:"category"`
	Difficulty   string `query:"difficulty"`
	Equipment    string `query:"equipment"`
	BackFriendly bool   `query:"back_friendly"`
	MuscleGroup  string `query:"muscle_group"`
}

func (h *ExerciseHandler) GetExercises(c *fiber.Ctx) error {
	var filter ExerciseFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid query parameters",
		})
	}

	query := database.DB.Model(&models.Exercise{})

	// Apply filters
	if filter.Category != "" {
		query = query.Where("category = ?", filter.Category)
	}
	if filter.Difficulty != "" {
		query = query.Where("difficulty = ?", filter.Difficulty)
	}
	if filter.Equipment != "" {
		query = query.Where("equipment = ?", filter.Equipment)
	}
	if filter.BackFriendly {
		query = query.Where("is_back_friendly = ?", true)
	}
	if filter.MuscleGroup != "" {
		query = query.Where("muscle_groups @> ?", "{"+filter.MuscleGroup+"}")
	}

	var exercises []models.Exercise
	if err := query.Find(&exercises).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to fetch exercises",
		})
	}

	return c.JSON(exercises)
}

func (h *ExerciseHandler) GetExercise(c *fiber.Ctx) error {
	exerciseID, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid exercise ID",
		})
	}

	var exercise models.Exercise
	if err := database.DB.Preload("BackIssueRestrictions").First(&exercise, exerciseID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{
			"error": "Exercise not found",
		})
	}

	return c.JSON(exercise)
}

func (h *ExerciseHandler) GetBackFriendlyExercises(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(uint)

	// Get user's back issues
	var backAssessments []models.BackAssessment
	if err := database.DB.Where("user_id = ? AND is_active = ?", userID, true).Find(&backAssessments).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to fetch user back assessments",
		})
	}

	// Get exercises that are back-friendly or not restricted for user's issues
	var exercises []models.Exercise
	query := database.DB.Where("is_back_friendly = ?", true)

	// If user has back issues, filter out restricted exercises
	if len(backAssessments) > 0 {
		for _, a := range backAssessments {
			if a.BackPainType == nil || *a.BackPainType == "" {
				continue
			}
			// We conservatively match on issue_type and is_restricted. The old severity-based
			// matching no longer maps directly to BackAssessment; ignore severity for now.
			query = query.Where("id NOT IN (SELECT exercise_id FROM back_issue_restrictions WHERE issue_type = ? AND is_restricted = ?)",
				*a.BackPainType, true)
		}
	}

	if err := query.Find(&exercises).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to fetch back-friendly exercises",
		})
	}

	return c.JSON(exercises)
}

func (h *ExerciseHandler) GetExerciseCategories(c *fiber.Ctx) error {
	var categories []string
	if err := database.DB.Model(&models.Exercise{}).Distinct("category").Pluck("category", &categories).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to fetch categories",
		})
	}

	return c.JSON(categories)
}

func (h *ExerciseHandler) GetMuscleGroups(c *fiber.Ctx) error {
	var muscleGroups []string
	if err := database.DB.Model(&models.Exercise{}).Distinct("muscle_groups").Pluck("muscle_groups", &muscleGroups).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to fetch muscle groups",
		})
	}

	// Flatten the array of arrays
	var allMuscleGroups []string
	for _, groups := range muscleGroups {
		// This would need to be parsed from the array format
		// For now, return as is
		allMuscleGroups = append(allMuscleGroups, groups)
	}

	return c.JSON(allMuscleGroups)
}
