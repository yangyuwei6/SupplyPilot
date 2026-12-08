package main

import (
	"errors"
	"flag"

	"gorm.io/driver/mysql"
	"gorm.io/gen"
	"gorm.io/gorm"

	appconfig "supplypilot/internal/config"
)

var (
	flagConf string
	flagDSN  string
	flagOut  string
)

func init() {
	flag.StringVar(&flagConf, "conf", "./configs/config.yaml", "config file path")
	flag.StringVar(&flagDSN, "dsn", "", "database DSN override for code generation")
	flag.StringVar(&flagOut, "out", "./internal/data/query", "generated query output path")
}

func generateModels(generator *gen.Generator) []interface{} {
	return []interface{}{
		generator.GenerateModel("products"),
		generator.GenerateModel("warehouses"),
		generator.GenerateModel("inventories"),
		generator.GenerateModel("inventory_transfers"),
		generator.GenerateModel("inventory_transfer_details"),
		generator.GenerateModel("inventory_movements"),
		generator.GenerateModel("sales_orders"),
		generator.GenerateModel("sales_order_details"),
		generator.GenerateModel("purchase_orders"),
		generator.GenerateModel("purchase_order_details"),
	}
}

func connectDB(dsn string) *gorm.DB {
	if dsn == "" {
		panic(errors.New("GEN: database DSN is empty"))
	}
	db, err := gorm.Open(mysql.Open(dsn))
	if err != nil {
		panic(err)
	}
	return db
}
func main() {
	// 从配置文件读取数据库的连接信息
	flag.Parse()

	dsn := flagDSN
	if dsn == "" {
		cfg, err := appconfig.Load(flagConf)
		if err != nil {
			panic(err)
		}
		dsn = cfg.Database.DSN
	}

	generator := gen.NewGenerator(gen.Config{
		OutPath:       flagOut,
		Mode:          gen.WithDefaultQuery | gen.WithQueryInterface,
		FieldNullable: true,
	})

	generator.UseDB(connectDB(dsn))

	generator.ApplyBasic(generateModels(generator)...)

	generator.Execute()
}
