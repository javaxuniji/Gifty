package router

import (
	"github.com/gin-gonic/gin"
	"github.com/yujianfx/gifty-server/internal/handler"
	"github.com/yujianfx/gifty-server/internal/middleware"
)

func RegisterRotuers(
	r *gin.Engine,
	authH *handler.AuthHandler,
	ledgerH *handler.LedgerHandler,
	entryH *handler.EntryHandler,
	aiH *handler.AIHandler,
	statsH *handler.StatsHandler,
	exportH *handler.ExportHandler,
	giftH *handler.GiftHandler,
) {
	// Global Middlewares
	r.Use(middleware.Logger())
	r.Use(middleware.CORS())

	api := r.Group("/api/v1")
	{
		// Public routes
		auth := api.Group("/auth")
		{
			auth.POST("/register", authH.Register)
			auth.POST("/login", authH.Login)
		}

		// AI Task callback/polling (can be public or authenticated, here we make it auth'd for security)

		// Protected routes
		protected := api.Group("")
		protected.Use(middleware.AuthMiddleware())
		{
			// Ledger
			ledgers := protected.Group("/ledgers")
			{
				ledgers.GET("", ledgerH.List)
				ledgers.POST("", ledgerH.Create)
				ledgers.GET("/:ledgerId", ledgerH.Get)
				ledgers.PUT("/:ledgerId", ledgerH.Update)
				ledgers.DELETE("/:ledgerId", ledgerH.Delete)

				// Ledger entries
				ledgers.GET("/:ledgerId/entries", entryH.List)
				ledgers.POST("/:ledgerId/entries", entryH.Create)

				// Ledger AI (receipt)
				ledgers.POST("/:ledgerId/ai/upload", aiH.Upload)
				ledgers.GET("/:ledgerId/ai/tasks", aiH.ListTasks)

				// Ledger Gifts AI
				ledgers.POST("/:ledgerId/gifts/ai/upload", giftH.UploadGift)
				ledgers.GET("/:ledgerId/gifts", giftH.ListGifts)

				// Smart amount quick-select
				ledgers.GET("/:ledgerId/entries/common-amounts", giftH.CommonAmounts)

				// Ledger Stats and Export
				ledgers.GET("/:ledgerId/stats", statsH.GetLedgerStats)
				ledgers.GET("/:ledgerId/export/xlsx", exportH.ExportExcel)
			}

			// Individual Entry Operations
			entries := protected.Group("/entries")
			{
				entries.PUT("/:id", entryH.Update)
				entries.DELETE("/:id", entryH.Delete)
			}

			// Individual AI Task Operations (receipts)
			aiTasks := protected.Group("/ai/tasks")
			{
				aiTasks.GET("/:taskId", aiH.GetTask)
				aiTasks.POST("/:taskId/confirm", aiH.ConfirmTask)
			}

			// Individual Gift AI Task Operations
			giftTasks := protected.Group("/ai/gift-tasks")
			{
				giftTasks.GET("/:taskId", giftH.GetGiftTask)
				giftTasks.POST("/:taskId/confirm", giftH.ConfirmGiftTask)
			}

			// Individual Gift item operations
			gifts := protected.Group("/gifts")
			{
				gifts.DELETE("/:id", giftH.DeleteGift)
			}
		}
	}
}
