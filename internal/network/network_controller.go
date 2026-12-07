package network

import (
	"log"
	"os"

	"lxcclusterscaler/internal/cloud/hetzner"
	"lxcclusterscaler/internal/database"
	"lxcclusterscaler/internal/models"
)

func CreateNetwork(provider string) models.ClusterNetwork {
	log.Println("Creating network with provider:", provider)
	network := models.ClusterNetwork{}

	switch provider {
	case "hetzner":
		var hcloud_token = os.Getenv("HCLOUD_TOKEN")
		if hcloud_token == "" {
			log.Fatal("HCLOUD_TOKEN environment variable is not set")
		}
		network = hetzner.CreateHetznerNetwork(hcloud_token)
	default:
		log.Println("Unsupported provider")
		return models.ClusterNetwork{Status: "Error"}
	}

	if network.Status == "Error" {
		log.Println("Error creating network")
		return models.ClusterNetwork{Status: "Error"}
	}

	log.Printf("Network created: %s\n", network.Name)
	database.InsertClusterNetwork(network)
	return network
}
