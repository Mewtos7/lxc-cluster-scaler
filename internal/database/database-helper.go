package database

import (
	"log"

	"lxcclusterscaler/internal/models"

	"github.com/glebarez/sqlite"

	"gorm.io/gorm"
)

func InitializeDatabase() {
	// Connect to the database
	db, err := gorm.Open(sqlite.Open("lxcclusterscaler.db"))
	if err != nil {
		log.Fatalf("Error %s when opening DB\n", err)
	}

	// Auto migrate the NodeServer model to create the table if it doesn't exist
	err = db.AutoMigrate(models.NodeServer{})
	if err != nil {
		log.Fatalf("Error %s when migrating DB\n", err)
	}

	log.Printf("Database initialized successfully")

}

func InsertNodeServer(nodeServer models.NodeServer) {
	db, err := gorm.Open(sqlite.Open("lxcclusterscaler.db"))
	if err != nil {
		log.Fatalf("Error %s when opening DB\n", err)
	}

	result := db.Create(&nodeServer)
	if result.Error != nil {
		log.Fatalf("Error %s when inserting NodeServer into DB\n", result.Error)
	}

	log.Printf("NodeServer inserted successfully: %s\n", nodeServer.Name)
}
