package main

import "fmt"

func calcularMaximo(nums []int, ch chan int) {
	max := nums[0]
	for _, n := range nums {
		if n > max {
			max = n
		}
	}
	ch <- max
}

func calcularProducto(nums []int, ch chan int) {
	prod := 1
	for _, n := range nums {
		prod *= n
	}
	ch <- prod
}

func contarPares(nums []int, ch chan int) {
	pares := 0
	for _, n := range nums {
		if n%2 == 0 {
			pares++
		}
	}
	ch <- pares
}

func main() {
	numeros := []int{2, 5, 8, 3, 4}

	// Crear un canal
	chMax := make(chan int)
	chProd := make(chan int)
	chPares := make(chan int)

	
	go calcularMaximo(numeros, chMax)
	go calcularProducto(numeros, chProd)
	go contarPares(numeros, chPares)

	// Recibir los resultados 
	fmt.Println("Lista:", numeros)
	fmt.Println("Máximo:", <-chMax)
	fmt.Println("Producto:", <-chProd)
	fmt.Println("Cantidad de pares:", <-chPares)
}