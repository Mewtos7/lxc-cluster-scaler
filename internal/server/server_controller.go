package server

import (
	"log"
	"os"

	"lxcclusterscaler/internal/cloud/hetzner"
	"lxcclusterscaler/internal/database"
	"lxcclusterscaler/internal/models"
	"lxcclusterscaler/internal/network"
)

func CreateNodeServer(provider string) models.NodeServer {
	log.Println("Creating node server with provider:", provider)
	NodeServer := models.NodeServer{}
	switch provider {
	case "hetzner":
		var hcloud_token = os.Getenv("HCLOUD_TOKEN")
		if hcloud_token == "" {
			log.Fatal("HCLOUD_TOKEN environment variable is not set")
		}
		//Temporary solution to create network and server in one function, will be refactored later
		Network := network.CreateNetwork(provider)
		NodeServer = hetzner.CreateHetznerServer(hcloud_token, Network)

	default:
		log.Println("Unsupported provider")
		return models.NodeServer{Status: "Error"}
	}

	if NodeServer.Status == "Error" {
		log.Println("Error creating node server")
		return models.NodeServer{Status: "Error"}
	}
	log.Printf("Node server created: %s\n", NodeServer.Name)
	database.InsertNodeServer(NodeServer)
	return NodeServer
}
