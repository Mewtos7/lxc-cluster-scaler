package server

import (
	"log"
	"os"

	"lxcclusterscaler/internal/cloud/hetzner"
	"lxcclusterscaler/internal/database"
	"lxcclusterscaler/internal/models"
)

func CreateNodeServer(cloudprovider string, network models.ClusterNetwork, clusterID string) models.NodeServer {
	log.Println("Creating node server with provider:", cloudprovider)
	NodeServer := models.NodeServer{}
	switch cloudprovider {
	case "hetzner":
		var hcloud_token = os.Getenv("HCLOUD_TOKEN")
		if hcloud_token == "" {
			log.Fatal("HCLOUD_TOKEN environment variable is not set")
		}
		NodeServer = hetzner.CreateHetznerServer(hcloud_token, network)
	default:
		log.Println("Unsupported provider")
		return models.NodeServer{Status: "Error"}
	}

	if NodeServer.Status == "Error" {
		log.Println("Server status is error")
		return models.NodeServer{Status: "Error"}
	}
	log.Printf("Node server created: %s\n", NodeServer.Name)
	// Insert the node server into the database, adding the cluster ID to the NodeServer struct
	NodeServer.ClusterID = clusterID
	database.InsertNodeServer(NodeServer)
	return NodeServer
}
