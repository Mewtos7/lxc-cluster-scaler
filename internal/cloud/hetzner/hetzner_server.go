package hetzner

import (
	"context"
	"log"

	"lxcclusterscaler/internal/models"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

func CreateHetznerServer(hcloud_token string, network models.ClusterNetwork) models.NodeServer {
	log.Println("Creating Hetzner server...")

	client := hcloud.NewClient(hcloud.WithToken(hcloud_token))
	ctx := context.TODO()

	start := true
	opts := hcloud.ServerCreateOpts{
		Image:    &hcloud.Image{Name: "debian-13"},
		Location: &hcloud.Location{Name: "nbg1"},
		Name:     "srvlx-nbg1-eva01",
		PublicNet: &hcloud.ServerCreatePublicNet{
			EnableIPv4: false,
			EnableIPv6: false,
			IPv4:       nil,
			IPv6:       nil,
		},
		ServerType:       &hcloud.ServerType{Name: "cpx32"},
		StartAfterCreate: &start,
	}
	if network.NetworkID != 0 {
		opts.Networks = []*hcloud.Network{
			{
				ID: network.NetworkID,
			},
		}
	}

	result, _, err := client.Server.Create(ctx, opts)
	if err != nil {
		log.Printf("Error %s when creating server\n", err)
		return models.NodeServer{
			Status: "Error",
		}
	}

	NodeServer := models.NodeServer{
		Name:        result.Server.Name,
		Status:      string(result.Server.Status),
		LastChanged: result.Server.Created.String(),
		CreatedAt:   result.Server.Created.String(),
		NetworkID:   network.NetworkID,
	}
	if len(result.Server.PrivateNet) > 0 {
		NodeServer.IPV4Private = result.Server.PrivateNet[0].IP.String()
	}

	return NodeServer
}
