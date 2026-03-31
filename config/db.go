package config

import (
	"fmt"
	"log"
	"os"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var GDB *gorm.DB

func ConnectDB() {
	lUser := os.Getenv("DB_USER")
	if lUser == "" {
		lUser = "root"
	}
	lPassword := os.Getenv("DB_PASSWORD")
	lHost := os.Getenv("DB_HOST")
	if lHost == "" {
		lHost = "127.0.0.1"
	}
	lPort := os.Getenv("DB_PORT")
	if lPort == "" {
		lPort = "3306"
	}
	lDbName := os.Getenv("DB_NAME")
	if lDbName == "" {
		lDbName = "mathew_garments"
	}

	lDsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local", lUser, lPassword, lHost, lPort, lDbName)
	
	lDatabase, lErr := gorm.Open(mysql.Open(lDsn), &gorm.Config{})
	if lErr != nil {
		log.Println("Warning: Could not connect to database immediately. Verify MySQL is running. ", lErr)
		return 
	}

	GDB = lDatabase
	log.Println("Database connection established")

	// Auto-Migrate Models
	// lErr = GDB.AutoMigrate(
	// 	&models.User{},
	// 	&models.LoginHistory{},
	// 	&models.Category{},
	// 	&models.Product{},
	// 	&models.ProductVariant{},
	// 	&models.ProductImage{},
	// 	&models.Cart{},
	// 	&models.CartItem{},
	// 	&models.Wishlist{},
	// 	&models.SearchLog{},
	// 	&models.Order{},
	// )
	// if lErr != nil {
	// 	log.Fatal("Failed to migrate database models:", lErr)
	// }
}
