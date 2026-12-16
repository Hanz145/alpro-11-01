package main

import "fmt"

const NMAX int = 2002

type tabKode [NMAX]int

func cariKode(T tabKode, n, x int, idx *int) {
	*idx = -1
	i := 0
	for i < n && *idx == -1 {
		if T[i] == x {
			*idx = i
		}
		i++
	}
}

func ubahKode(T *tabKode, idx, baru int) {
	T[idx] = baru
}

func cetak(T tabKode, n int) {
	for i := 0; i < n; i++ {
		fmt.Println(T[i])
	}
}

func main() {
	var daftar tabKode
	var n, cari, pengganti, posisiIdx int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&daftar[i])
	}

	fmt.Scan(&cari)
	cariKode(daftar, n, cari, &posisiIdx)

	if posisiIdx != -1 {
		fmt.Printf("Barang dengan kode %d terdaftar pada posisi ke-%d\n", cari, posisiIdx+1)
		fmt.Scan(&pengganti)
		ubahKode(&daftar, posisiIdx, pengganti)
		fmt.Println("Daftar kode barang setelah terjadi perubahan data:")
		cetak(daftar, n)
	} else {
		fmt.Println("Kode barang tidak ditemukan dalam sistem")
	}
}