package models

type Cluster struct {
	ID          string
	Name        string
	Status      string
	NodeCount   int
	LastChanged string
	CreatedAt   string
}
