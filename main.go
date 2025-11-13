package main

import (
	"fmt"
	"resource_management/slurm"
)

func main() {

	partition := partition.Partition{Name: "long"}
	nodes := partition.DetermineNodeList()
  NCores := partition.NumberOfCores()
  fmt.Println(nCores)
	fmt.Println(nodes)

}
