package main

import (
	"log/slog"
	"os"

	"github.com/Kotaro-Yamagishi/expense-ddd/internal/di"
	infraMySQL "github.com/Kotaro-Yamagishi/expense-ddd/internal/infrastructure/mysql"
	"github.com/Kotaro-Yamagishi/expense-ddd/internal/server"
	"github.com/joho/godotenv"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// .env 読み込み
	if err := godotenv.Load(); err != nil {
		logger.Warn("failed to load .env file, using environment variables", "error", err)
	}

	// DB 接続
	db, err := infraMySQL.NewDB(infraMySQL.Config{
		Host:     getEnv("DB_HOST", "localhost"),
		Port:     getEnv("DB_PORT", "13306"),
		User:     getEnv("DB_USER", "app"),
		Password: getEnv("DB_PASSWORD", "password"),
		DBName:   getEnv("DB_NAME", "expense_ddd"),
	})
	if err != nil {
		logger.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()
	logger.Info("database connected")

	app, err := di.InitializeApp(db, logger)
	if err != nil {
		logger.Error("failed to initialize app", "error", err)
		os.Exit(1)
	}

	server.Run(app.InvoiceHandler, app.MemberHandler, app.ApprovalRuleHandler, logger)
}

func getEnv(key, defaultValue string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultValue
}
