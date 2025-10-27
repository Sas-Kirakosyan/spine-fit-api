package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/yourname/fitspine-api/internal/config"
	"github.com/yourname/fitspine-api/internal/database"
	"github.com/yourname/fitspine-api/internal/handlers"
	"github.com/yourname/fitspine-api/internal/middleware"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Connect to database
	database.Connect(cfg)
	database.Migrate()

	// Create Fiber app
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{
				"error": err.Error(),
			})
		},
	})

	// Middleware
	app.Use(middleware.SetupCORS())
	app.Use(middleware.SetupLogger())

	// Store JWT secret in locals for handlers
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("jwt_secret", cfg.JWTSecret)
		return c.Next()
	})

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"message": "Fitspine API is running",
		})
	})

	// Initialize handlers
	authHandler := &handlers.AuthHandler{}
	userHandler := &handlers.UserHandler{}
	exerciseHandler := &handlers.ExerciseHandler{}
	workoutHandler := &handlers.WorkoutHandler{}

	// API routes
	api := app.Group("/api/v1")

	// Auth routes
	auth := api.Group("/auth")
	auth.Post("/register", authHandler.Register)
	auth.Post("/login", authHandler.Login)

	// Protected routes
	protected := api.Group("/", middleware.AuthRequired())

	// User routes
	user := protected.Group("/user")
	user.Get("/profile", userHandler.GetProfile)
	user.Put("/profile", userHandler.UpdateProfile)
	// Back assessments (replaces old back-issues endpoints)
	user.Get("/back-assessments", userHandler.GetBackAssessments)
	user.Post("/back-assessments", userHandler.AddBackAssessment)
	user.Put("/back-assessments/:id", userHandler.UpdateBackAssessment)
	user.Delete("/back-assessments/:id", userHandler.DeleteBackAssessment)

	// Exercise routes
	exercises := api.Group("/exercises")
	exercises.Get("/", exerciseHandler.GetExercises)
	exercises.Get("/categories", exerciseHandler.GetExerciseCategories)
	exercises.Get("/muscle-groups", exerciseHandler.GetMuscleGroups)
	exercises.Get("/:id", exerciseHandler.GetExercise)
	exercises.Get("/back-friendly", middleware.AuthRequired(), exerciseHandler.GetBackFriendlyExercises)

	// Workout routes
	workouts := protected.Group("/workouts")
	workouts.Get("/plans", workoutHandler.GetWorkoutPlans)
	workouts.Post("/plans", workoutHandler.CreateWorkoutPlan)
	workouts.Get("/plans/:id", workoutHandler.GetWorkoutPlan)
	workouts.Post("/", workoutHandler.CreateWorkout)
	workouts.Post("/:id/exercises", workoutHandler.AddExerciseToWorkout)
	workouts.Post("/:id/start", workoutHandler.StartWorkoutSession)
	workouts.Put("/sessions/:id/complete", workoutHandler.CompleteWorkoutSession)
	workouts.Get("/history", workoutHandler.GetWorkoutHistory)

	// Start server
	log.Printf("Server starting on port %s", cfg.AppPort)
	log.Fatal(app.Listen(":" + cfg.AppPort))
}
