package database

import (
	"log"

	"github.com/yourname/fitspine-api/internal/config"
	"github.com/yourname/fitspine-api/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func Connect(cfg config.Config) {
	var err error

	// Configure GORM logger based on environment
	var gormLogger logger.Interface
	if cfg.AppEnv == "dev" {
		gormLogger = logger.Default.LogMode(logger.Info)
	} else {
		gormLogger = logger.Default.LogMode(logger.Silent)
	}

	DB, err = gorm.Open(postgres.Open(cfg.DBDsn), &gorm.Config{
		Logger: gormLogger,
	})

	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	log.Println("Database connected successfully")
}

func Migrate() {
	err := DB.AutoMigrate(
		&models.User{},
		&models.BackAssessment{},
		&models.Exercise{},
		&models.BackIssueRestriction{},
		&models.WorkoutPlan{},
		&models.Workout{},
		&models.WorkoutExercise{},
		&models.WorkoutSession{},
		&models.WorkoutSessionExercise{},
	)

	if err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	log.Println("Database migration completed successfully")
}

func GetDB() *gorm.DB {
	return DB
}
