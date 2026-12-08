package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"supplypilot/internal/biz"
	"supplypilot/internal/config"
	"supplypilot/internal/data"
	"supplypilot/internal/handler"
	"supplypilot/internal/router"
)

func main() {
	configPath := flag.String("conf", "./configs/config.yaml", "config file path")
	address := flag.String("addr", ":8080", "HTTP listen address")
	flag.Parse()

	if err := run(*configPath, *address); err != nil {
		log.Fatal(err)
	}
}

func run(configPath, address string) error {
	cfg, err := config.Load(configPath)
	if err != nil {
		return err
	}

	db, err := data.NewMySQL(cfg.Database)
	if err != nil {
		return fmt.Errorf("connect to MySQL: %w", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("get MySQL connection pool: %w", err)
	}
	defer sqlDB.Close()

	storage := data.NewData(db)
	productRepo := data.NewProductRepo(storage)
	warehouseRepo := data.NewWarehouseRepo(storage)
	inventoryRepo := data.NewInventoryRepo(storage)
	salesRepo := data.NewSalesRepo(storage)
	procurementRepo := data.NewProcurementRepo(storage)
	products := handler.NewProductHandler(biz.NewProductUsecase(productRepo))
	warehouses := handler.NewWarehouseHandler(biz.NewWarehouseUsecase(warehouseRepo))
	inventory := handler.NewInventoryHandler(biz.NewInventoryUsecase(inventoryRepo))
	sales := handler.NewSalesHandler(biz.NewSalesUsecase(salesRepo, inventoryRepo, storage.InTx))
	procurement := handler.NewProcurementHandler(biz.NewProcurementUsecase(procurementRepo, inventoryRepo, storage.InTx))

	server := &http.Server{
		Addr:    address,
		Handler: router.SetupRouter(products, warehouses, inventory, sales, procurement),
	}
	log.Printf("SupplyPilot HTTP server listening on %s", address)
	return server.ListenAndServe()
}
