package basics

import "fmt"

type AlienSpecies struct {
	Name  string
	Power int
}

func superSaiyanAlien(saiyan *AlienSpecies) {
	saiyan.Power += 10000
}

func StructureBasics() {
	alienSpecies := &AlienSpecies{
		Name:  "Goku",
		Power: 9000,
	}
	fmt.Printf("Name -> %v\n", alienSpecies.Name)
	fmt.Printf("Power -> %v\n", alienSpecies.Power)

	superSaiyanAlien(alienSpecies)
	fmt.Printf("Alien Power Level: %v\n", alienSpecies.Power)
}
