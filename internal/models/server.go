package models

type NodeServer struct {
	ID          int
	Name        string
	IPV4Private string
	Status      string
	LastChanged string
	CreatedAt   string
	NetworkID   int64
	ClusterID   string
}
