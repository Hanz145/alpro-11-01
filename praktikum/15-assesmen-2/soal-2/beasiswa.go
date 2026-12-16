package main
import "fmt"

const NMAX int = 100
type pelamar struct {
	nim  int
	nama string
	ipk  float64
}
type tabPelamar [NMAX]pelamar

func sortByIPK(T *tabPelamar, n int) {
	var i, j, idxMax int
	var temp pelamar
	for i = 0; i < n-1; i++ {
		idxMax = i
		for j = i + 1; j < n; j++ {
			if T[j].ipk > T[idxMax].ipk || (T[j].ipk == T[idxMax].ipk && T[j].nim < T[idxMax].nim) {
				idxMax = j
			}
		}
		temp = T[i]
		T[i] = T[idxMax]
		T[idxMax] = temp
	}
}

func cetakPeringkat(T tabPelamar, n, k int) {
	var i, batas int
	fmt.Println("Peringkat Seluruh Pelamar:")
	for i = 0; i < n; i++ {
		fmt.Printf("%d. %d - %s (IPK: %.2f)\n", i+1, T[i].nim, T[i].nama, T[i].ipk)
	}
	batas = k
	if n < k {
		batas = n
	}
	fmt.Println("\nDaftar Penerima Beasiswa:")
	for i = 0; i < batas; i++ {
		fmt.Printf("%d. %d - %s (IPK: %.2f)\n", i+1, T[i].nim, T[i].nama, T[i].ipk)
	}
}

func sequentialSearchNIM(T tabPelamar, n, nimCari int) int {
	var i, idx int
	idx = -1
	i = 0
	for i < n && idx == -1 {
		if T[i].nim == nimCari {
			idx = i
		}
		i++
	}
	return idx
}

func prosesQuery(T tabPelamar, n, k, q int) {
	var i, nimCari, idx int
	fmt.Println("\nHasil Verifikasi NIM:")
	for i = 0; i < q; i++ {
		fmt.Scan(&nimCari)
		idx = sequentialSearchNIM(T, n, nimCari)
		if idx == -1 {
			fmt.Printf("NIM %d: Tidak terdaftar sebagai pelamar\n", nimCari)
		} else if idx < k {
			fmt.Printf("NIM %d (%s): Terdaftar - Penerima Beasiswa (Peringkat %d)\n", T[idx].nim, T[idx].nama, idx+1)
		} else {
			fmt.Printf("NIM %d (%s): Terdaftar - Bukan Penerima Beasiswa (Peringkat %d)\n", T[idx].nim, T[idx].nama, idx+1)
		}
	}
}

func main() {
	var T tabPelamar
	var n, k, q, i int

	fmt.Scan(&n, &k, &q)
	for i = 0; i < n; i++ {
		fmt.Scan(&T[i].nim, &T[i].nama, &T[i].ipk)
	}

	sortByIPK(&T, n)
	cetakPeringkat(T, n, k)
	prosesQuery(T, n, k, q)
}