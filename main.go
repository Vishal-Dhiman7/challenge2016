package main

import (
	"fmt"
	"log"

	"qube-cinema/distributor"
	"qube-cinema/geography"
)

func main() {

	world, err := geography.LoadFromCSV("cities.csv")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Loaded Countries:", len(world.Countries))

	// DISTRIBUTOR1
	d1 := distributor.NewDistributor("DISTRIBUTOR1", nil, world)
	d1.AddInclude("India")
	d1.AddInclude("United States")
	d1.AddExclude("Karnataka")
	d1.AddExclude("Chennai")

	// DISTRIBUTOR2 < DISTRIBUTOR1
	d2 := distributor.NewDistributor("DISTRIBUTOR2", d1, world)
	if err := d2.AddInclude("India"); err != nil {
		log.Fatal(err)
	}
	d2.AddExclude("Tamil Nadu")

	// DISTRIBUTOR3 < DISTRIBUTOR2
	d3 := distributor.NewDistributor("DISTRIBUTOR3", d2, world)

	// Here will get error because in DISTRIBUTOR1 we excluded Karnataka and hubli comes under Karnataka.
	if err := d3.AddInclude("Hubli"); err != nil {
		fmt.Println("Expected error:", err)
	}

	fmt.Println("\n----- DISTRIBUTOR1 -----")
	fmt.Println("Chicago:", d1.HasPermission("Chicago"))
	fmt.Println("Chennai:", d1.HasPermission("Chennai"))
	fmt.Println("Karnataka:", d1.HasPermission("Karnataka"))

	fmt.Println("\n----- DISTRIBUTOR2 -----")
	fmt.Println("Hubli:", d2.HasPermission("Hubli"))
	fmt.Println("Tamil Nadu:", d2.HasPermission("Tamil Nadu"))
	fmt.Println("Maharashtra:", d2.HasPermission("Maharashtra"))

	fmt.Println("\n----- DISTRIBUTOR3 -----")
	fmt.Println("Hubli:", d3.HasPermission("Hubli"))
	fmt.Println("India:", d3.HasPermission("India"))
}
