package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"bank/handler"
	"bank/logs"
	"bank/repository"
	"bank/service"

	"github.com/gofiber/fiber/v2"
	"github.com/spf13/viper"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	initTimeZone()
	initConfig()

	db := initDatabase()
	db.AutoMigrate(&repository.Customer{},&repository.Account{})

	customerRepository := repository.NewCustomerRepositoryDB(db)
	customerService := service.NewCustomerService(customerRepository)
	customerHandler := handler.NewCustomerHandler(customerService)

	app := fiber.New()
	customerHandler.RegisterRoutes(app)

	port := fmt.Sprintf(":%v", viper.GetInt("app.port"))
	logs.Info("Banking service started at port" + viper.GetString("app.port"))
	app.Listen(port)

}

func initConfig() {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	err := viper.ReadInConfig()
	if err != nil {
		panic(err)
	}
}

func initTimeZone() {
	ict, err := time.LoadLocation("Asia/Bangkok")
	if err != nil {
		panic(err)
	}

	time.Local = ict
}

func initDatabase() *gorm.DB {
	dsn := fmt.Sprintf("host=%v port=%v user=%v password=%v dbname=%v sslmode=disable", viper.GetString("db.host"), viper.GetInt("db.port"), viper.GetString("db.username"), viper.GetString("db.password"), viper.GetString("db.database"))

	newLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags), // io writer
		logger.Config{
			SlowThreshold: time.Second, // Slow SQL threshold
			LogLevel:      logger.Info, // Log level
			Colorful:      true,        // Disable color
		},
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: newLogger,
	})

	if err != nil {
		panic("Failed to connect to database!")
	}

	postgresDB, err := db.DB()
	if err != nil {
		panic(err)
	}

	postgresDB.SetConnMaxLifetime(30 * time.Minute)
	postgresDB.SetMaxOpenConns(10)
	postgresDB.SetMaxIdleConns(10)

	return db
}
