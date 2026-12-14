package network

import (
	"log"
	"os"

	"lxcclusterscaler/internal/cloud/hetzner"
	"lxcclusterscaler/internal/database"
	"lxcclusterscaler/internal/models"
)

func CreateNetwork(cloudprovider string) models.ClusterNetwork {
	log.Println("Creating network with provider:", cloudprovider)
	network := models.ClusterNetwork{}

	switch cloudprovider {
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
		log.Println("Network status is error")
		return models.ClusterNetwork{Status: "Error"}
	}

	log.Printf("Network created: %s\n", network.Name)
	database.InsertClusterNetwork(network)
	return network
}
