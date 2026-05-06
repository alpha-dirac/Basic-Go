package basics

import "fmt"

func MethodsBasics() {
	personOne := viltrumite{name: "Nolan Grayson", power: 9001}
	personOne.super()
	fmt.Printf("Power -> %v\n", personOne.power)
	personTwo := new(viltrumite)
	personTwo.super()
	fmt.Printf("Person Two Power -> %v\n", personTwo.power)
}

type viltrumite struct {
	name  string
	power int
}

func (v *viltrumite) super() {
	v.power += 10000
}

func newViltrumite(name string, power int) viltrumite {
	return viltrumite{
		name:  name,
		power: power,
	}
}
