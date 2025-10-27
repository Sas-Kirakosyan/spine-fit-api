package seed

import (
	"log"

	"github.com/yourname/fitspine-api/internal/database"
	"github.com/yourname/fitspine-api/internal/models"
)

func SeedExercises() {
	exercises := []models.Exercise{
		// Core and Back-Friendly Exercises
		{
			Name:           "Dead Bug",
			Description:    "A core stability exercise that strengthens the deep core muscles without putting stress on the lower back",
			Category:       "core",
			MuscleGroups:   []string{"core", "abs", "lower_back"},
			Equipment:      "bodyweight",
			Difficulty:     "beginner",
			Instructions:   "Lie on your back with arms extended toward ceiling and knees bent at 90 degrees. Slowly lower right arm and left leg toward floor, then return to start. Repeat with opposite arm and leg.",
			IsBackFriendly: true,
		},
		{
			Name:           "Bird Dog",
			Description:    "A stability exercise that strengthens the core and improves spinal stability",
			Category:       "core",
			MuscleGroups:   []string{"core", "glutes", "lower_back"},
			Equipment:      "bodyweight",
			Difficulty:     "beginner",
			Instructions:   "Start on hands and knees. Extend right arm forward and left leg back, keeping hips level. Hold briefly, then return to start. Repeat with opposite arm and leg.",
			IsBackFriendly: true,
		},
		{
			Name:           "Glute Bridge",
			Description:    "Strengthens the glutes and posterior chain while being gentle on the lower back",
			Category:       "strength",
			MuscleGroups:   []string{"glutes", "hamstrings", "lower_back"},
			Equipment:      "bodyweight",
			Difficulty:     "beginner",
			Instructions:   "Lie on your back with knees bent and feet flat. Lift hips up by squeezing glutes, creating a straight line from knees to shoulders. Lower with control.",
			IsBackFriendly: true,
		},
		{
			Name:           "Plank",
			Description:    "A full-body core exercise that builds stability and strength",
			Category:       "core",
			MuscleGroups:   []string{"core", "abs", "shoulders"},
			Equipment:      "bodyweight",
			Difficulty:     "beginner",
			Instructions:   "Start in push-up position, but rest on forearms. Keep body in straight line from head to heels. Hold position while breathing normally.",
			IsBackFriendly: true,
		},
		{
			Name:           "Cat-Cow Stretch",
			Description:    "A gentle mobility exercise that helps maintain spinal flexibility",
			Category:       "flexibility",
			MuscleGroups:   []string{"spine", "core"},
			Equipment:      "bodyweight",
			Difficulty:     "beginner",
			Instructions:   "Start on hands and knees. Arch back and look up (cow), then round spine and look down (cat). Move slowly and smoothly.",
			IsBackFriendly: true,
		},
		{
			Name:           "Wall Sit",
			Description:    "A lower body exercise that strengthens legs without loading the spine",
			Category:       "strength",
			MuscleGroups:   []string{"quadriceps", "glutes"},
			Equipment:      "bodyweight",
			Difficulty:     "beginner",
			Instructions:   "Stand with back against wall. Slide down until knees are at 90 degrees. Hold position while keeping back flat against wall.",
			IsBackFriendly: true,
		},
		{
			Name:           "Clamshells",
			Description:    "Strengthens the glute medius and improves hip stability",
			Category:       "strength",
			MuscleGroups:   []string{"glutes", "hips"},
			Equipment:      "bodyweight",
			Difficulty:     "beginner",
			Instructions:   "Lie on side with knees bent. Keep feet together and lift top knee while keeping hips stacked. Lower with control.",
			IsBackFriendly: true,
		},
		{
			Name:           "Side Plank",
			Description:    "Strengthens the core and improves lateral stability",
			Category:       "core",
			MuscleGroups:   []string{"core", "obliques", "shoulders"},
			Equipment:      "bodyweight",
			Difficulty:     "intermediate",
			Instructions:   "Lie on side with elbow under shoulder. Lift hips up to create straight line from head to feet. Hold position.",
			IsBackFriendly: true,
		},
		// Exercises to avoid with back issues
		{
			Name:           "Deadlift",
			Description:    "A compound exercise that can be harmful for those with lower back issues",
			Category:       "strength",
			MuscleGroups:   []string{"glutes", "hamstrings", "lower_back", "traps"},
			Equipment:      "barbell",
			Difficulty:     "intermediate",
			Instructions:   "Stand with feet hip-width apart, holding barbell. Hinge at hips to lower bar, then drive hips forward to stand up.",
			IsBackFriendly: false,
		},
		{
			Name:           "Squat",
			Description:    "A fundamental exercise that may need modification for back issues",
			Category:       "strength",
			MuscleGroups:   []string{"quadriceps", "glutes", "core"},
			Equipment:      "bodyweight",
			Difficulty:     "beginner",
			Instructions:   "Stand with feet shoulder-width apart. Lower down as if sitting back into a chair, then return to standing.",
			IsBackFriendly: false,
		},
		{
			Name:           "Bent-Over Row",
			Description:    "A pulling exercise that can stress the lower back",
			Category:       "strength",
			MuscleGroups:   []string{"lats", "rhomboids", "biceps", "lower_back"},
			Equipment:      "dumbbells",
			Difficulty:     "intermediate",
			Instructions:   "Bend forward at hips, keeping back straight. Pull weights to sides, squeezing shoulder blades together.",
			IsBackFriendly: false,
		},
	}

	for _, exercise := range exercises {
		if err := database.DB.Create(&exercise).Error; err != nil {
			log.Printf("Error creating exercise %s: %v", exercise.Name, err)
		}
	}

	log.Println("Exercises seeded successfully")
}

func SeedBackIssueRestrictions() {
	// Get exercises that are not back-friendly
	var exercises []models.Exercise
	database.DB.Where("is_back_friendly = ?", false).Find(&exercises)

	restrictions := []models.BackIssueRestriction{
		// Deadlift restrictions
		{
			ExerciseID:   9, // Deadlift
			IssueType:    "l5_s1_disc",
			Severity:     "mild",
			IsRestricted: true,
			Notes:        "Avoid with any L5-S1 disc issues. Use dead bug or glute bridge instead.",
		},
		{
			ExerciseID:   9, // Deadlift
			IssueType:    "l5_s1_disc",
			Severity:     "moderate",
			IsRestricted: true,
			Notes:        "Strictly avoid with moderate L5-S1 disc issues.",
		},
		{
			ExerciseID:   9, // Deadlift
			IssueType:    "l5_s1_disc",
			Severity:     "severe",
			IsRestricted: true,
			Notes:        "Absolutely contraindicated with severe L5-S1 disc issues.",
		},
		{
			ExerciseID:   9, // Deadlift
			IssueType:    "sciatica",
			Severity:     "mild",
			IsRestricted: true,
			Notes:        "Can aggravate sciatic nerve. Use alternative exercises.",
		},
		{
			ExerciseID:   9, // Deadlift
			IssueType:    "sciatica",
			Severity:     "moderate",
			IsRestricted: true,
			Notes:        "High risk of aggravating sciatic pain.",
		},
		{
			ExerciseID:   9, // Deadlift
			IssueType:    "sciatica",
			Severity:     "severe",
			IsRestricted: true,
			Notes:        "Contraindicated with severe sciatica.",
		},
		// Squat restrictions
		{
			ExerciseID:   10, // Squat
			IssueType:    "l5_s1_disc",
			Severity:     "severe",
			IsRestricted: true,
			Notes:        "Avoid deep squats with severe L5-S1 disc issues. Use wall sit or partial squats instead.",
		},
		{
			ExerciseID:   10, // Squat
			IssueType:    "sciatica",
			Severity:     "severe",
			IsRestricted: true,
			Notes:        "Deep squats can compress sciatic nerve. Use chair-assisted squats instead.",
		},
		// Bent-over row restrictions
		{
			ExerciseID:   11, // Bent-Over Row
			IssueType:    "l5_s1_disc",
			Severity:     "moderate",
			IsRestricted: true,
			Notes:        "Bent-over position can stress L5-S1. Use seated or supported rowing instead.",
		},
		{
			ExerciseID:   11, // Bent-Over Row
			IssueType:    "l5_s1_disc",
			Severity:     "severe",
			IsRestricted: true,
			Notes:        "Avoid bent-over positions with severe L5-S1 issues.",
		},
		{
			ExerciseID:   11, // Bent-Over Row
			IssueType:    "sciatica",
			Severity:     "moderate",
			IsRestricted: true,
			Notes:        "Bent-over position can aggravate sciatic nerve.",
		},
		{
			ExerciseID:   11, // Bent-Over Row
			IssueType:    "sciatica",
			Severity:     "severe",
			IsRestricted: true,
			Notes:        "Contraindicated with severe sciatica.",
		},
	}

	for _, restriction := range restrictions {
		if err := database.DB.Create(&restriction).Error; err != nil {
			log.Printf("Error creating restriction: %v", err)
		}
	}

	log.Println("Back issue restrictions seeded successfully")
}

func SeedAll() {
	log.Println("Starting database seeding...")
	SeedExercises()
	SeedBackIssueRestrictions()
	log.Println("Database seeding completed!")
}
