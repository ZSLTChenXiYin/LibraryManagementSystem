package log

import (
	"LibraryManagementSystem/core/conf"

	"github.com/ZSLTChenXiYin/MyGO/logger"
	"go.uber.org/zap"
)

var (
	std_logger  *logger.StdLogger
	zap_logger  *zap.Logger
	gorm_logger *logger.ZapGormLogger
)

func Init() error {
	std_logger = logger.NewStdLogger(conf.Conf())

	var err error
	zap_logger, err = logger.NewStandardZapConfig(conf.Conf()).Build()
	if err != nil {
		return err
	}

	gorm_logger = logger.NewZapGormLogger(std_logger, zap_logger)

	return nil
}

func StdLogger() *logger.StdLogger {
	return std_logger
}

func ZapLogger() *zap.Logger {
	return zap_logger
}

func GormLogger() *logger.ZapGormLogger {
	return gorm_logger
}
