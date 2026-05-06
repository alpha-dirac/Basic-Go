package basics

import "fmt"

func FunctionBasics() {
	log("https logs pending")
	add(10, 90)

	_, exists := power("Goku")

	if exists == false {
		fmt.Println("The power level is absurd")
	} else {
		fmt.Println("The power level is fine")
	}
}

func log(message string) {
	fmt.Printf("Message log -> %v\n", message)
}

func add(a, b int) {
	sum := a + b
	fmt.Printf("Sum -> %v\n", sum)
}

func power(name string) (int, bool) {
	fmt.Printf("Name -> %v\n", name)
	return 9001, false
}
