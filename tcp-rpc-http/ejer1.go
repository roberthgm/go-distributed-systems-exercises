package main

import "fmt"

func main() {
	fmt.Println("$$$$$$$$$$$$$$$-VARIABLES-$$$$$$$$$$$$$$$")
	//var nombre string = "Robert"
	//var sueldo float64 = 1000.49
	//var años_servicio int = 5
	//declaracion corta de variables
	//name := "roberth"
	//salary := 2500.75
	//
	// years_service := 12
	var name2 string
	var salary2 float64
	var years_service2 int
	fmt.Print("write the name of the worker: ")
	fmt.Scanln(&name2)
	fmt.Print("enter the salary of the worker: ")
	fmt.Scanln(&salary2)
	fmt.Print("enter the years ago of the service in his company: ")
	fmt.Scanln(&years_service2)
	fmt.Println("name's:", name2)
	fmt.Println("salary's: ", salary2)
	fmt.Println("years of service: ", years_service2)
	//fmt.Println("name of the worker: ", nombre, "and his coworker is: ", name)
	//fmt.Println("Sueldo del trabajador: ", sueldo, "his coworker salary is: ", salary)
	//fmt.Println("Años de servicio: ", años_servicio, " also his coworker years service is: ", years_service)

}
