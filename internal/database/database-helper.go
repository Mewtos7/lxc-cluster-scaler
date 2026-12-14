package database

import (
	"log"

	"lxcclusterscaler/internal/models"

	"github.com/glebarez/sqlite"

	"gorm.io/gorm"
)

func InitializeDatabase() {
	log.Printf("Initializing database...")
	db, err := gorm.Open(sqlite.Open("lxcclusterscaler.db"))
	if err != nil {
		log.Fatalf("Error %s when opening DB\n", err)
	}

	// Auto migrate the models to create the tables if they don't exist
	err = db.AutoMigrate(
		models.NodeServer{},
		models.ClusterNetwork{},
		models.Cluster{},
	)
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

func InsertClusterNetwork(clusterNetwork models.ClusterNetwork) {
	db, err := gorm.Open(sqlite.Open("lxcclusterscaler.db"))
	if err != nil {
		log.Fatalf("Error %s when opening DB\n", err)
	}

	result := db.Create(&clusterNetwork)
	if result.Error != nil {
		log.Fatalf("Error %s when inserting ClusterNetwork into DB\n", result.Error)
	}

	log.Printf("ClusterNetwork inserted successfully: %s\n", clusterNetwork.Name)
}

func InsertCluster(cluster models.Cluster) {
	db, err := gorm.Open(sqlite.Open("lxcclusterscaler.db"))
	if err != nil {
		log.Fatalf("Error %s when opening DB\n", err)
	}

	result := db.Create(&cluster)
	if result.Error != nil {
		log.Fatalf("Error %s when inserting Cluster into DB\n", result.Error)
	}

	log.Printf("Cluster inserted successfully: %s\n", cluster.Name)
}
