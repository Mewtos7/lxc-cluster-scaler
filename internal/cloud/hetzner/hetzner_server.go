package hetzner

import (
	"context"
	"log"
	"os"

	"lxcclusterscaler/internal/models"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

var hcloud_token string = os.Getenv("HCLOUD_TOKEN")

func init() {
	if hcloud_token == "" {
		log.Fatal("HCLOUD_TOKEN environment variable is not set")
	}
}

func CreateHetznerServer() models.NodeServer {
	log.Println("Creating Hetzner server...")

	client := hcloud.NewClient(hcloud.WithToken(hcloud_token))
	ctx := context.TODO()

	start := true
	result, _, err := client.Server.Create(ctx, hcloud.ServerCreateOpts{
		Image:    &hcloud.Image{Name: "debian-13"},
		Location: &hcloud.Location{Name: "nbg1"},
		Name:     "srvlx-nbg1-eva01",
		PublicNet: &hcloud.ServerCreatePublicNet{
			EnableIPv4: false,
			EnableIPv6: false,
			IPv4:       nil,
			IPv6:       nil,
		},
		ServerType: &hcloud.ServerType{Name: "cpx32"},

		StartAfterCreate: &start,
	})
	if err != nil {
		log.Printf("Error %s when creating server\n", err)
		return models.NodeServer{
			Status: "Error",
		}
	}

	hetznerServer := result.Server

	NodeServer := models.NodeServer{
		Name:        hetznerServer.Name,
		IP:          hetznerServer.PublicNet.IPv4.IP.String(),
		Status:      string(hetznerServer.Status),
		LastChanged: hetznerServer.Created.String(),
		CreatedAt:   hetznerServer.Created.String(),
	}

	return NodeServer
}
