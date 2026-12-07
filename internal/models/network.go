package models

type ClusterNetwork struct {
	ID          int
	NetworkID   int64
	Name        string
	IPRange     string
	Subnets     string
	Status      string
	LastChanged string
	CreatedAt   string
}
