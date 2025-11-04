package handlers

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/lib/pq"
	"github.com/yourname/fitspine-api/internal/database"
	"github.com/yourname/fitspine-api/internal/models"
	"gorm.io/gorm"
)

type UserHandler struct {
	DB *gorm.DB
}

// UpdateProfileRequest mirrors the expanded profile fields in models.User
type UpdateProfileRequest struct {
	FirstName          string   `json:"first_name"`
	LastName           string   `json:"last_name"`
	DateOfBirth        *string  `json:"date_of_birth"`
	Gender             *string  `json:"gender"`
	Height             *float64 `json:"height"`
	CurrentWeight      *float64 `json:"current_weight"`
	GoalWeight         *float64 `json:"goal_weight"`
	BodyFatPercent     *float64 `json:"body_fat_percent"`
	TrainingExperience string   `json:"training_experience"`
	TrainingFrequency  *uint8   `json:"training_frequency"`
}

// BackAssessmentRequest represents incoming back assessment payloads
type BackAssessmentRequest struct {
	BackPainType     *string  `json:"back_pain_type"`
	PainLevel        *int16   `json:"pain_level"`
	PainPoint        *string  `json:"pain_point"`
	Triggers         []string `json:"triggers"`
	CanSquatPainFree *bool    `json:"can_squat_pain_free"`
	IsActive         bool     `json:"is_active"`
}

func (h *UserHandler) GetProfile(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(uint)

	var user models.User
	if err := database.DB.Preload("BackAssessments").First(&user, userID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{
			"error": "User not found",
		})
	}

	// Remove password from response
	user.Password = ""

	return c.JSON(user)
}

// Helper function to convert interface{} slice to []string
func makeStringSlice(i interface{}) []string {
	if i == nil {
		return nil
	}
	interfaceSlice, ok := i.([]interface{})
	if !ok {
		return nil
	}
	result := make([]string, len(interfaceSlice))
	for i, v := range interfaceSlice {
		result[i], _ = v.(string)
	}
	return result
}

func (h *UserHandler) UpdateProfile(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(uint)

	// Use a map to allow for direct JSON parsing of all fields including nested ones
	var updateData map[string]interface{}
	if err := c.BodyParser(&updateData); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// Load existing user with relationships
	var user models.User
	if err := database.DB.Preload("BackAssessments").Preload("WorkoutPlans").First(&user, userID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{
			"error": "User not found",
		})
	}

	// Extract relationship data before updating main fields
	backAssessmentsData := updateData["back_assessments"]
	workoutPlansData := updateData["workout_plans"]

	// Remove fields we don't want to update directly
	delete(updateData, "id")
	delete(updateData, "password")
	delete(updateData, "email")
	delete(updateData, "created_at")
	delete(updateData, "updated_at")
	delete(updateData, "deleted_at")
	delete(updateData, "back_assessments")
	delete(updateData, "workout_plans")

	// Start a transaction for updating user and relationships
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		// Update the main user fields first
		if err := tx.Model(&user).Updates(updateData).Error; err != nil {
			return err
		}

		// Handle back assessments if provided
		if backAssessmentsData != nil {
			if backAssessments, ok := backAssessmentsData.([]interface{}); ok {
				// First, remove existing assessments
				if err := tx.Where("user_id = ?", userID).Delete(&models.BackAssessment{}).Error; err != nil {
					return err
				}

				// Then create new ones
				for _, assessment := range backAssessments {
					if assessmentMap, ok := assessment.(map[string]interface{}); ok {
						bpType := assessmentMap["back_pain_type"].(string)
						pLevel := int16(assessmentMap["pain_level"].(float64))
						pPoint := assessmentMap["pain_point"].(string)
						canSquat := assessmentMap["can_squat_pain_free"].(bool)
						isActive := assessmentMap["is_active"].(bool)

						if err := tx.Create(&models.BackAssessment{
							UserID:           userID,
							BackPainType:     &bpType,
							PainLevel:        &pLevel,
							PainPoint:        &pPoint,
							Triggers:         pq.StringArray(makeStringSlice(assessmentMap["triggers"])),
							CanSquatPainFree: &canSquat,
							IsActive:         isActive,
						}).Error; err != nil {
							return err
						}
					}
				}
			}
		}

		// Handle workout plans if provided
		if workoutPlansData != nil {
			if workoutPlans, ok := workoutPlansData.([]interface{}); ok {
				// First, remove existing plans
				if err := tx.Where("user_id = ?", userID).Delete(&models.WorkoutPlan{}).Error; err != nil {
					return err
				}

				// Then create new ones
				for _, plan := range workoutPlans {
					if planMap, ok := plan.(map[string]interface{}); ok {
						name := planMap["name"].(string)
						description := ""
						if desc, ok := planMap["description"].(string); ok {
							description = desc
						}
						difficulty := "beginner"
						if diff, ok := planMap["difficulty"].(string); ok {
							difficulty = diff
						}
						duration := 0
						if dur, ok := planMap["duration"].(float64); ok {
							duration = int(dur)
						}
						isActive := true
						if active, ok := planMap["is_active"].(bool); ok {
							isActive = active
						}

						if err := tx.Create(&models.WorkoutPlan{
							UserID:      userID,
							Name:        name,
							Description: description,
							Duration:    duration,
							Difficulty:  difficulty,
							IsActive:    isActive,
						}).Error; err != nil {
							return err
						}
					}
				}
			}
		}

		return nil
	})

	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to update profile: " + err.Error(),
		})
	}

	// Reload the user with all relationships to return updated data
	if err := database.DB.Preload("BackAssessments").Preload("WorkoutPlans").First(&user, userID).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to reload user data",
		})
	}

	// Remove password from response
	user.Password = ""
	return c.JSON(user)
}

func (h *UserHandler) AddBackAssessment(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(uint)

	var req BackAssessmentRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	backAssessment := models.BackAssessment{
		UserID:           userID,
		BackPainType:     req.BackPainType,
		PainLevel:        req.PainLevel,
		PainPoint:        req.PainPoint,
		Triggers:         pq.StringArray(req.Triggers),
		CanSquatPainFree: req.CanSquatPainFree,
		IsActive:         req.IsActive,
	}

	if err := database.DB.Create(&backAssessment).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to add back assessment",
		})
	}

	return c.Status(201).JSON(backAssessment)
}

func (h *UserHandler) GetBackAssessments(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(uint)

	var assessments []models.BackAssessment
	if err := database.DB.Where("user_id = ?", userID).Find(&assessments).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to fetch back assessments",
		})
	}

	return c.JSON(assessments)
}

func (h *UserHandler) UpdateBackAssessment(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(uint)
	assessmentID, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid assessment ID",
		})
	}

	var req BackAssessmentRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	var assessment models.BackAssessment
	if err := database.DB.Where("id = ? AND user_id = ?", assessmentID, userID).First(&assessment).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{
			"error": "Back assessment not found",
		})
	}

	// Update fields
	if req.BackPainType != nil {
		assessment.BackPainType = req.BackPainType
	}
	if req.PainLevel != nil {
		assessment.PainLevel = req.PainLevel
	}
	if req.PainPoint != nil {
		assessment.PainPoint = req.PainPoint
	}
	if req.Triggers != nil {
		assessment.Triggers = pq.StringArray(req.Triggers)
	}
	if req.CanSquatPainFree != nil {
		assessment.CanSquatPainFree = req.CanSquatPainFree
	}
	assessment.IsActive = req.IsActive

	if err := database.DB.Save(&assessment).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to update back assessment",
		})
	}

	return c.JSON(assessment)
}

func (h *UserHandler) DeleteBackAssessment(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(uint)
	assessmentID, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid assessment ID",
		})
	}

	if err := database.DB.Where("id = ? AND user_id = ?", assessmentID, userID).Delete(&models.BackAssessment{}).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to delete back assessment",
		})
	}

	return c.Status(204).Send(nil)
}
