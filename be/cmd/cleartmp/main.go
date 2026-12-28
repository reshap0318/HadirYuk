package main

import (
	"flag"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/joho/godotenv"

	"github.com/reshap0318/hadirYuk/internal/database"
	"github.com/reshap0318/hadirYuk/internal/helpers"
	"github.com/reshap0318/hadirYuk/internal/repositories"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	dir := flag.String("dir", helpers.GetEnv("TMP_DIR", "storage/public/tmp"), "Directory to clean")
	age := flag.Int("age", 24, "Delete files older than this many hours")
	dryRun := flag.Bool("dry-run", false, "Print files that would be deleted without deleting")
	flag.Parse()

	logger, err := helpers.NewLoggerWithSuffix("storage/private/logs", "cleartmp")
	if err != nil {
		log.Fatalf("[cleartmp] failed to initialize logger: %v", err)
	}
	defer logger.Close()

	threshold := time.Now().Add(-time.Duration(*age) * time.Hour)

	logger.Printf("Scanning: %s (files older than %dh)", *dir, *age)
	if *dryRun {
		logger.Println("DRY RUN — no files will be deleted")
	}

	deleted, skipped, errors := 0, 0, 0

	err = filepath.WalkDir(*dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			logger.Printf("Error accessing %s: %v", path, err)
			errors++
			return nil
		}

		// skip directories
		if d.IsDir() {
			return nil
		}

		info, err := d.Info()
		if err != nil {
			logger.Printf("Error reading info %s: %v", path, err)
			errors++
			return nil
		}

		if info.ModTime().After(threshold) {
			skipped++
			return nil
		}

		if *dryRun {
			logger.Printf("  [dry-run] would delete: %s (modified: %s)", path, info.ModTime().Format(time.DateTime))
			deleted++
			return nil
		}

		if err := helpers.DeleteFile(path); err != nil {
			logger.Printf("Failed to delete %s: %v", path, err)
			errors++
			return nil
		}

		logger.Printf("  deleted: %s", path)
		deleted++
		return nil
	})

	if err != nil {
		logger.Fatalf("Failed to walk directory %s: %v", *dir, err)
	}

	if !*dryRun {
		if err := deleteExpiredSessions(); err != nil {
			logger.Printf("Failed to delete expired login sessions: %v", err)
			errors++
		} else {
			logger.Println("Expired login sessions deleted")
		}
	}

	logger.Printf("Done — deleted: %d, skipped: %d, errors: %d", deleted, skipped, errors)
	if errors > 0 {
		os.Exit(1)
	}
}

func deleteExpiredSessions() error {
	db, err := database.NewMySQL(database.MySQLConfig{
		Host:     helpers.GetEnv("DB_HOST", "127.0.0.1"),
		Port:     helpers.GetEnv("DB_PORT", "3306"),
		User:     helpers.GetEnv("DB_USERNAME", "root"),
		Password: helpers.GetEnv("DB_PASSWORD", ""),
		DBName:   helpers.GetEnv("DB_DATABASE", "hadir_yuk"),
	})
	if err != nil {
		return err
	}
	return repositories.NewUserSessionRepository(db).DeleteExpired()
}
