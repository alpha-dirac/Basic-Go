package basics

import "fmt"

func VariableBasics() {
	var power int
	power = 1000
	fmt.Printf("It's over %d\n", power)

	var isActive bool
	fmt.Println(isActive)

	myPower := getPower()
	fmt.Printf("Power level -> %v\n", myPower)

	name, powerLevel := "Goku", 9000
	fmt.Printf("Name %v :  Power level %v\n", name, powerLevel)

	city, country := "Los Angeles", "United State Of America"
	fmt.Printf("City: %v Country: %v\n", city, country)

}

func getPower() int {
	return 9001
}
