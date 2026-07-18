package database

import (
	"time"

	"github.com/workshopin/backend/internal/config"
	"github.com/workshopin/backend/internal/models"
	"github.com/workshopin/backend/pkg/logger"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var Log = logger.Log

func New(cfg *config.DatabaseConfig) *gorm.DB {
	dsn := cfg.DSN()

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		logger.Log.Fatalf("failed to connect to database: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		logger.Log.Fatalf("failed to get underlying sql.DB: %v", err)
	}

	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetime) * time.Second)

	if err := sqlDB.Ping(); err != nil {
		logger.Log.Fatalf("failed to ping database: %v", err)
	}

	logger.Log.Infof("database connected: %s:%d/%s", cfg.Host, cfg.Port, cfg.Name)

	autoMigrate(db)
	seed(db)

	return db
}

func autoMigrate(db *gorm.DB) {
	err := db.AutoMigrate(
		&models.Role{},
		&models.User{},
		&models.Bank{},
		&models.Organizer{},
		&models.BankAccountOrganizer{},
		&models.Category{},
		&models.Facility{},
		&models.EventFacility{},
		&models.Event{},
		&models.Ticket{},
		&models.Participant{},
		&models.Transaction{},
		&models.Settlement{},
		&models.SettlementItem{},
		&models.Refund{},
		&models.SupportTicket{},
		&models.EventCheckin{},
	)
	if err != nil {
		logger.Log.Fatalf("failed to auto-migrate: %v", err)
	}
	logger.Log.Info("database migration completed")
}

