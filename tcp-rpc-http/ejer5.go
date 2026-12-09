package main

import "fmt"

func main() {
	numeros := []int{1, 2, 3, 4, 5}
	fmt.Println("numero", numeros[0])
	fmt.Print("total de numeros: ", len(numeros))
	numeros = append(numeros, 6, 7, 8, 9, 10)
	fmt.Println("numeros aumentados desspues: ", numeros)
	numeros[4] = 32
	parte_numeros := numeros[1:5] //sub array del 2d al 6to element
	fmt.Println("parte de numeros: ", parte_numeros)
}
