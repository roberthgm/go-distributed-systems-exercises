package main

import "fmt"

func main() {
	// Bucle for sencillo
	//for i := 0; i <= 5; i++ {
	//	fmt.Println(i)

	//}
	//bucle while
	//contador := 1
	//suma := 0
	//for contador <= 5 {
	//	suma += contador
	//	fmt.Println(contador)
	//	contador++

	//}
	//fmt.Println("la suma total es: ", suma)

	//for infinito
	//contador := 1
	//for {
	//		if contador > 5 {
	//		break
	//	}
	//	fmt.Println(contador)
	//	contador++
	//}
	//For continue
	//sumar numeros impares del 1 al 10
	//suma := 0
	//for i := 1; i <= 10; i++ {
	//		if i%2 == 0 {
	//			continue
	//		}
	//		suma += i
	//		fmt.Println(i)
	//	}
	//	fmt.Println("La suma total es: ", suma)

	//for con range
	frutas := []string{"manzana", "zanahoria", "cebolla", "fideo", "python"}
	for indice, fruta := range frutas {
		fmt.Println("fruta", indice+1, ":", fruta, "\n")
	}
}
