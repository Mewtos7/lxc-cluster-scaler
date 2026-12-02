package server

import (
	"log"

	"lxcclusterscaler/internal/cloud/hetzner"
)

func CreateNodeServer(provider string) {
	log.Println("Selecting cloud provider:", provider)
	switch provider {
	case "hetzner":
		NodeServer := hetzner.CreateHetznerServer()
		if NodeServer.Status == "Error" {
			log.Println("Error creating Hetzner server")
			return
		}
		log.Printf("Node server created: %s\n", NodeServer.Name)
	default:
		log.Println("Unsupported provider")
	}
}
