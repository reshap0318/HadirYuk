package main

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/pressly/goose/v3"
	"github.com/reshap0318/hadirYuk/cmd/migration/seeders"
	"github.com/reshap0318/hadirYuk/internal/database"
	"github.com/reshap0318/hadirYuk/internal/helpers"
	"gorm.io/gorm"
)

//go:embed migrations/*.sql
var embedMigrations embed.FS

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Get database configuration from environment
	dbConnection := helpers.GetEnv("DB_CONNECTION", "mysql")
	dbHost := helpers.GetEnv("DB_HOST", "127.0.0.1")
	dbPort := helpers.GetEnv("DB_PORT", "3306")
	dbUser := helpers.GetEnv("DB_USERNAME", "root")
	dbPassword := helpers.GetEnv("DB_PASSWORD", "")
	dbName := helpers.GetEnv("DB_DATABASE", "boilerplate")

	if dbHost == "" || dbPort == "" || dbUser == "" || dbName == "" {
		log.Fatal("Database configuration is incomplete. Please set DB_HOST, DB_PORT, DB_USERNAME, and DB_DATABASE")
	}

	if dbConnection != "mysql" {
		log.Fatalf("Migrations are written for MySQL only, got DB_CONNECTION=%s", dbConnection)
	}

	// Initialize database connection
	db := initDB(dbHost, dbPort, dbUser, dbPassword, dbName)

	// Parse command
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]
	seed := command == "up" && len(os.Args) == 3 && os.Args[2] == "--seed"
	if len(os.Args) > 2 && !seed {
		printUsage()
		os.Exit(1)
	}

	switch command {
	case "up":
		runMigration(db, "up")
		if seed {
			runSeed(db)
		}
	case "down":
		runMigration(db, "down")
	case "dummy":
		runDummySeed(db)
	case "refresh":
		runMigration(db, "reset")
		runSeed(db)
	case "status":
		runStatus(db)
	default:
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("Usage: go run cmd/migration/main.go <command>")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  up         Apply pending migrations, existing data is kept")
	fmt.Println("  up --seed  Same as up, then insert default data (first install)")
	fmt.Println("  down       Rollback last migration")
	fmt.Println("  dummy      Insert dummy portfolio/demo data (employees, shifts, attendance history)")
	fmt.Println("  refresh    Rollback all, re-apply migrations, and seed data")
	fmt.Println("  status     Show migration status")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  go run cmd/migration/main.go up")
	fmt.Println("  go run cmd/migration/main.go down")
	fmt.Println("  go run cmd/migration/main.go up --seed")
	fmt.Println("  go run cmd/migration/main.go dummy")
	fmt.Println("  go run cmd/migration/main.go refresh")
	fmt.Println("  go run cmd/migration/main.go status")
}

func createProvider(db *gorm.DB) *goose.Provider {
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("Failed to get database connection: %v", err)
	}
	migrations, err := fs.Sub(embedMigrations, "migrations")
	if err != nil {
		log.Fatalf("Failed to read migrations: %v", err)
	}
	provider, err := goose.NewProvider(goose.DialectMySQL, sqlDB, migrations)
	if err != nil {
		log.Fatalf("Failed to create migration provider: %v", err)
	}
	return provider
}

func runMigration(db *gorm.DB, command string) {
	provider := createProvider(db)
	ctx := context.Background()

	switch command {
	case "up":
		fmt.Println("Running migrations...")
		results, err := provider.Up(ctx)
		if err != nil {
			log.Fatalf("Migration failed: %v", err)
		}
		fmt.Printf("✓ Applied %d migration(s) successfully!\n", len(results))
		for _, r := range results {
			fmt.Printf("  → %s (%s)\n", r.Source.Path, r.Duration)
		}

	case "down":
		fmt.Println("Rolling back last migration...")
		result, err := provider.Down(ctx)
		if err != nil {
			log.Fatalf("Rollback failed: %v", err)
		}
		fmt.Printf("✓ Rolled back %s successfully!\n", result.Source.Path)

	case "reset":
		fmt.Println("Rolling back all migrations...")
		results, err := provider.DownTo(ctx, 0)
		if err != nil {
			log.Fatalf("Reset failed: %v", err)
		}
		fmt.Printf("✓ Rolled back %d migration(s)\n", len(results))
		runMigration(db, "up")
	}
}

func runStatus(db *gorm.DB) {
	statuses, err := createProvider(db).Status(context.Background())
	if err != nil {
		log.Fatalf("Failed to get migration status: %v", err)
	}

	fmt.Println("Migration status:")
	for _, m := range statuses {
		fmt.Printf("  [%s] %s\n", m.State, m.Source.Path)
	}
}

func runSeed(db *gorm.DB) {
	fmt.Println("\n🌱 Seeding default data...")
	fmt.Println("")

	// Seed in correct order
	permIDs := seeders.SeedPermissions(db)
	roleIDs := seeders.SeedRoles(db)
	userEmails := seeders.SeedUsers(db)
	seeders.SeedRolePermissions(db, roleIDs, permIDs)
	seeders.SeedUserRoles(db, userEmails, roleIDs)
	fmt.Println("\n✅ Seeding completed!")
}

func runDummySeed(db *gorm.DB) {
	fmt.Println("\n🌱 Seeding dummy portfolio data...")
	fmt.Println("")

	if err := seeders.SeedDummyData(db); err != nil {
		log.Fatalf("Dummy seed failed: %v", err)
	}

	fmt.Println("\n✅ Dummy data seeding completed!")
}

func initDB(dbHost, dbPort, dbUser, dbPassword, dbName string) *gorm.DB {
	db, err := database.NewMySQL(database.MySQLConfig{
		Host:     dbHost,
		Port:     dbPort,
		User:     dbUser,
		Password: dbPassword,
		DBName:   dbName,
	})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	return db
}
