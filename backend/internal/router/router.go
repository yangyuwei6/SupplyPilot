package router

import (
	"github.com/gin-gonic/gin"
	"supplypilot/internal/handler"
)

func SetupRouter(productHandler *handler.ProductHandler, warehouseHandler *handler.WarehouseHandler, inventoryHandler *handler.InventoryHandler, salesHandler *handler.SalesHandler, procurementHandler *handler.ProcurementHandler) *gin.Engine {

	r := gin.Default()

	// API 路由
	api := r.Group("/api/v1")
	{
		// 商品模块
		products := api.Group("/products")
		{
			products.POST("", productHandler.Create)
			products.GET("", productHandler.List)
			products.GET("/:id", productHandler.GetByID)
			products.PUT("/:id", productHandler.Update)
			products.DELETE("/:id", productHandler.Delete)
		}

		// 仓库模块
		warehouses := api.Group("/warehouses")
		{
			warehouses.POST("", warehouseHandler.Create)
			warehouses.GET("", warehouseHandler.List)
			warehouses.GET("/:id", warehouseHandler.GetByID)
			warehouses.PUT("/:id", warehouseHandler.Update)
		}

		inventory := api.Group("/inventory")
		{
			inventory.GET("", inventoryHandler.ListStocks)
			inventory.POST("/receipts", inventoryHandler.ReceiveOpeningStock)
			inventory.POST("/transfers", inventoryHandler.CreateTransfer)
			inventory.GET("/transfers", inventoryHandler.ListTransfers)
			inventory.GET("/transfers/:id", inventoryHandler.GetTransferByID)
			inventory.POST("/transfers/:id/dispatch", inventoryHandler.DispatchTransfer)
			inventory.POST("/transfers/:id/receive", inventoryHandler.ReceiveTransfer)
			inventory.POST("/transfers/:id/cancel", inventoryHandler.CancelTransfer)
		}

		sales := api.Group("/sales")
		{
			sales.POST("/orders", salesHandler.CreateOrder)
			sales.GET("/orders", salesHandler.ListOrders)
			sales.GET("/orders/:id", salesHandler.GetOrderByID)
			sales.POST("/orders/:id/ship", salesHandler.ShipOrder)
			sales.POST("/orders/:id/cancel", salesHandler.CancelOrder)
			sales.GET("/summary", salesHandler.SummarizeSales)
		}

		procurement := api.Group("/procurement")
		{
			procurement.POST("/orders", procurementHandler.CreateOrder)
			procurement.GET("/orders", procurementHandler.ListOrders)
			procurement.GET("/orders/:id", procurementHandler.GetOrderByID)
			procurement.PUT("/orders/:id", procurementHandler.UpdateOrder)
			procurement.POST("/orders/:id/receive", procurementHandler.ReceivePurchaseOrder)
			procurement.POST("/orders/:id/cancel", procurementHandler.CancelOrder)
		}
	}

	return r
}
