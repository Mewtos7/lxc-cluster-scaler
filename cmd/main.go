package main

import (
	"lxcclusterscaler/internal/cluster"
	"lxcclusterscaler/internal/database"
)

func main() {
	database.InitializeDatabase()
	cluster.InitializeCluster()
}
