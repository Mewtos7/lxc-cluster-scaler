package cluster

import (
	"log"
	"time"
	"uuid"

	"lxcclusterscaler/internal/database"
	"lxcclusterscaler/internal/models"
	"lxcclusterscaler/internal/network"
	"lxcclusterscaler/internal/server"
)

func InitializeCluster() {
	cloudprovider := "hetzner"
	clusterID := uuid.New().String()
	log.Println("Initialize cluster...")
	Network := network.CreateNetwork(cloudprovider)
	if Network.Status == "Error" {
		log.Printf("Cluster cannot be created due to network creation error")
		return
	}
	NodeServer := server.CreateNodeServer(cloudprovider, Network, clusterID)
	if NodeServer.Status == "Error" {
		log.Printf("Cluster cannot be created due to node server creation error")
		return
	}
	log.Printf("Cluster initialized succesfully")
	Cluster := models.Cluster{
		// TODO: Name should be set dynamically, not implementes yet
		ID:     clusterID,
		Name:   "lxc_cluster",
		Status: "Active",
		// TODO: Set manually, multiple or dynamic node count not implemented yet
		NodeCount:   1,
		LastChanged: time.Now().String(),
		CreatedAt:   time.Now().String(),
	}
	database.InsertCluster(Cluster)
}
