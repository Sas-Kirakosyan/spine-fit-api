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

func (h *UserHandler) UpdateProfile(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(uint)

	var req UpdateProfileRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	var user models.User
	if err := database.DB.First(&user, userID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{
			"error": "User not found",
		})
	}

	// Update fields if provided
	if req.FirstName != "" {
		user.FirstName = req.FirstName
	}
	if req.LastName != "" {
		user.LastName = req.LastName
	}
	if req.DateOfBirth != nil {
		// parsing date string is intentionally left to the caller; keep as-is
	}
	if req.Gender != nil {
		user.Gender = req.Gender
	}
	if req.Height != nil {
		user.Height = req.Height
	}
	if req.CurrentWeight != nil {
		user.CurrentWeight = req.CurrentWeight
	}
	if req.GoalWeight != nil {
		user.GoalWeight = req.GoalWeight
	}
	if req.BodyFatPercent != nil {
		user.BodyFatPercent = req.BodyFatPercent
	}
	if req.TrainingExperience != "" {
		user.TrainingExperience = req.TrainingExperience
	}
	if req.TrainingFrequency != nil {
		user.TrainingFrequency = *req.TrainingFrequency
	}

	if err := database.DB.Save(&user).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to update profile",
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
