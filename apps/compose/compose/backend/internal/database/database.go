package database

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"kaja-backend/internal/models"
)

// Initialize establece la conexión a la base de datos
func Initialize(databaseURL string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(databaseURL), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Configurar pool de conexiones
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(25)
	sqlDB.SetConnMaxLifetime(5 * time.Minute)

	// Habilitar logs SQL en modo desarrollo
	if os.Getenv("NODE_ENV") != "production" {
		db = db.Debug()
	}

	// Configurar context con timeout para ping
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Ejecutar ping para verificar conexión
	if err := sqlDB.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	log.Println("✅ Conexión a la base de datos establecida")
	return db, nil
}

// AutoMigrate ejecuta migraciones automáticas basadas en las entidades definidas
func AutoMigrate(db *gorm.DB) error {
	err := db.AutoMigrate(
		&models.User{},
		&models.Tenant{},
		&models.Branch{},
		&models.Device{},
		&models.Shift{},
		&models.Sale{},
		&models.Payment{},
		&models.Inventory{},
		&models.Shrinkage{},
		&models.AuditLog{},
		&models.SyncLog{},
		&models.Backup{},
		&models.Subscription{},
		&models.ActivationToken{},
		&models.Role{},
		&models.UserPermission{},
		&models.Table{},
		&models.Order{},
		&models.OrderItem{},
		&models.RecipeItem{},
	)
	if err != nil {
		return fmt.Errorf("failed to auto-migrate: %w", err)
	}

	log.Println("✅ Migraciones automáticas ejecutadas exitosamente")
	return nil
}
