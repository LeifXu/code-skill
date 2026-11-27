package global

import (
	"gin-layered-skeleton/config"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

var (
	// Config stores global configuration.
	Config *config.Config
	// Log stores the global structured logger.
	Log *zap.Logger
	// DB stores the global database handle.
	DB *gorm.DB
)
