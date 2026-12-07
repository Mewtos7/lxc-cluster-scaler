package hetzner

import (
	"context"
	"log"
	"net"

	"lxcclusterscaler/internal/models"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

func CreateHetznerNetwork(hcloud_token string) models.ClusterNetwork {

	client := hcloud.NewClient(hcloud.WithToken(hcloud_token))
	ctx := context.TODO()

	network, _, err := client.Network.Create(ctx, hcloud.NetworkCreateOpts{
		ExposeRoutesToVSwitch: false,
		IPRange: &net.IPNet{
			IP:   net.ParseIP("10.0.0.0"),
			Mask: net.CIDRMask(16, 32),
		},
		Name: "cluster_network",
		Subnets: []hcloud.NetworkSubnet{
			{
				IPRange: &net.IPNet{
					IP:   net.ParseIP("10.0.1.0"),
					Mask: net.CIDRMask(24, 32),
				},
				NetworkZone: hcloud.NetworkZoneEUCentral,
				Type:        hcloud.NetworkSubnetTypeCloud,
				VSwitchID:   1000,
			},
		},
	})
	if err != nil {
		log.Printf("Error %s when creating network\n", err)
		return models.ClusterNetwork{Status: "Error"}
	}

	ClusterNetwork := models.ClusterNetwork{
		NetworkID:   network.ID,
		Name:        network.Name,
		Status:      "Created",
		Subnets:     network.Subnets[0].IPRange.String(),
		IPRange:     network.IPRange.String(),
		CreatedAt:   network.Created.String(),
		LastChanged: network.Created.String(),
	}

	return ClusterNetwork

}
