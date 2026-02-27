package main

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/yujianfx/gifty-server/internal/config"
	"github.com/yujianfx/gifty-server/internal/handler"
	"github.com/yujianfx/gifty-server/internal/model"
	"github.com/yujianfx/gifty-server/internal/pkg/llm"
	"github.com/yujianfx/gifty-server/internal/repository"
	"github.com/yujianfx/gifty-server/internal/router"
	"github.com/yujianfx/gifty-server/internal/service"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	// 1. Load config
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 2. Connect DB
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=Local",
		cfg.Database.Username,
		cfg.Database.Password,
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.DBName,
		cfg.Database.Charset,
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// 3. Auto Migrate (in a real app, use proper migration tools)
	err = db.AutoMigrate(&model.User{}, &model.Ledger{}, &model.Entry{}, &model.AITask{}, &model.GiftItem{})
	if err != nil {
		log.Fatalf("Failed to auto migrate: %v", err)
	}

	// 4. Initialize Dependency Injection

	// Repositories
	ledgerRepo := repository.NewLedgerRepo(db)
	entryRepo := repository.NewEntryRepo(db)
	aiTaskRepo := repository.NewAITaskRepo(db)
	giftItemRepo := repository.NewGiftItemRepo(db)

	// Services
	authSvc := service.NewAuthService(db)
	ledgerSvc := service.NewLedgerService(ledgerRepo)
	entrySvc := service.NewEntryService(entryRepo, ledgerRepo)
	llmClient := llm.NewLLMClient(cfg.AI)
	aiSvc := service.NewAIService(aiTaskRepo, entryRepo, ledgerRepo, llmClient)
	giftSvc := service.NewGiftService(giftItemRepo, ledgerRepo, aiTaskRepo, llmClient)
	statsSvc := service.NewStatsService(entryRepo, ledgerRepo)

	// Handlers
	authH := handler.NewAuthHandler(authSvc)
	ledgerH := handler.NewLedgerHandler(ledgerSvc)
	entryH := handler.NewEntryHandler(entrySvc)
	aiH := handler.NewAIHandler(aiSvc)
	statsH := handler.NewStatsHandler(statsSvc)
	exportH := handler.NewExportHandler(entryRepo, ledgerRepo)
	giftH := handler.NewGiftHandler(giftSvc, entryRepo)

	// 5. Setup Router
	if cfg.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.Default()

	// 6. Serve static files (uploads)
	r.Static("/uploads", cfg.Upload.Path)

	router.RegisterRotuers(r, authH, ledgerH, entryH, aiH, statsH, exportH, giftH)

	// 7. Start Server
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("Server starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
