package db

import (
	"fmt"
	"log"
	"os"

	"task-go-proj/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// ---------------------------------------------------------
// ConnectDB opens a connection to PostgreSQL using GORM.
//
// GORM is an ORM — Object-Relational Mapper.
// Instead of writing SQL yourself:
//     INSERT INTO tasks (title, status) VALUES ('buy milk', 'todo')
// You write Go:
//     db.Create(&Task{Title: "buy milk", Status: "todo"})
// GORM converts it to SQL for you.
//
// The connection details come from ENVIRONMENT VARIABLES
// so the same code works locally and on a server
// without changing any code — just change the env vars.
// ---------------------------------------------------------

func ConnectDB() (*gorm.DB, error) {
	host := os.Getenv("DB_HOST")
	user := os.Getenv("DB_USER")
	pass := os.Getenv("DB_PASS")
	name := os.Getenv("DB_NAME")
	port := os.Getenv("DB_PORT")

	// Sensible defaults for local development
	if host == "" {
		host = "localhost"
	}
	if user == "" {
		user = "postgres"
	}
	if pass == "" {
		pass = "postgres"
	}
	if name == "" {
		name = "taskdb"
	}
	if port == "" {
		port = "5432"
	}

	// DSN = Data Source Name — the connection string
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		host, user, pass, name, port,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// AutoMigrate looks at the Task struct and:
	//   - Creates the "tasks" table if it doesn't exist
	//   - Adds new columns if you added new fields
	//   - Does NOT delete columns (safe)
	if err := db.AutoMigrate(&models.Task{}, &models.User{}); err != nil {
		return nil, fmt.Errorf("failed to migrate: %w", err)
	}

	log.Println("Database connected and migrated")
	return db, nil
}
