package main

import "fmt"

type data [999]int

func mengurutkan(n int, angka []int) {
	// 1. Input n bilangan (bisa dipisah spasi maupun Enter)
	for i := 0; i < n; i++ {
		fmt.Scan(&angka[i])
	}

	// 2. Pengurutan Bubble Sort
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-1-i; j++ {
			if angka[j] > angka[j+1] {
				bridge := angka[j]
				angka[j] = angka[j+1]
				angka[j+1] = bridge
			}
		}
	}

	// 3. Cetak hasil
	for i := 0; i < n; i++ {
		fmt.Println(angka[i])
	}
}

func main() {
	var n int
	var bilangan data

	_, err := fmt.Scan(&n)
	if err != nil || n <= 0 || n > 999 {
		fmt.Println("Input n tidak valid (harus angka 1 sampai 999)")
		return
	}

	mengurutkan(n, bilangan[:n])
}