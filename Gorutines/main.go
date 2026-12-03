package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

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

	fmt.Print("Ingresa los números separados por espacio: ")
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()

	partes := strings.Fields(scanner.Text())
	var numeros []int
	for _, p := range partes {
		num, _ := strconv.Atoi(p)
		numeros = append(numeros, num)
	}

	chMax := make(chan int)
	chProd := make(chan int)
	chPares := make(chan int)

	go calcularMaximo(numeros, chMax)
	go calcularProducto(numeros, chProd)
	go contarPares(numeros, chPares)

	// resultados
	fmt.Println("Máximo:", <-chMax)
	fmt.Println("Producto:", <-chProd)
	fmt.Println("Cantidad de pares:", <-chPares)
}