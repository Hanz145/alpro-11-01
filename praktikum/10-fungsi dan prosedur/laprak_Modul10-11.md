# <h1 align="center">Laporan Praktikum 10 dan 11- Fungsi dan Prosedur</h1>
<p align="center">Reihan - 109092600002</p>

## Dasar Teori

### A. Fungsi
Fungsi adalah blok kode yang menjalankan tugas tertentu dan mengembalikan nilai melalui menggunakan `return`.

### B. Prosedur
Prosedur adalah blok kode yang menjalankan tugas tertentu, tetapi biasanya tidak mengembalikan nilai.

<!-- Tambahkan poin A, B, C, ... atau sub-topik 1, 2, 3, ... sesuai kebutuhan modul -->

## Guided

### 1. harike.go (Fungsi)
```go
package main

import "fmt"

// Fungsi untuk mengecek tahun kabisat
func kabisat(tahun int) bool {
	return (tahun%4 == 0 && tahun%100 != 0) || (tahun%400 == 0)
}

// Fungsi untuk mengembalikan jumlah hari pada bulan tertentu dalam suatu tahun
func jumlahHari(bulan, tahun int) int {
	var hari int
	if bulan == 2 {
		if kabisat(tahun) {
			hari = 29
		} else {
			hari = 28
		}
	} else if bulan == 4 || bulan == 6 || bulan == 9 || bulan == 11 {
		hari = 30
	} else {
		hari = 31
	}
	return hari
}

// Fungsi untuk menghitung hari ke-berapa dalam tahun tersebut menggunakan perulangan
func hariKe(tanggal, bulan, tahun int) int {
	var total int = 0
	var i int
	for i = 1; i < bulan; i++ {
		total = total + jumlahHari(i, tahun)
	}
	total = total + tanggal
	return total
}

func main() {
	var tanggal, bulan, tahun int
	fmt.Scan(&tanggal, &bulan, &tahun)

	// Menghitung urutan hari dalam tahun
	urutanHari := hariKe(tanggal, bulan, tahun)

	// Menentukan jumlah total hari dalam satu tahun (kabisat = 366, biasa = 365)
	var totalHariTahun int
	if kabisat(tahun) {
		totalHariTahun = 366
	} else {
		totalHariTahun = 365
	}

	// Menghitung sisa hari hingga akhir tahun
	sisaHari := totalHariTahun - urutanHari

	// Menampilkan keluaran sesuai format
	fmt.Printf("Hari ke-%d\n", urutanHari)
	fmt.Printf("Sisa hari dalam tahun %d: %d\n", tahun, sisaHari)
}
```

#### Deskripsi
Program ini menggunakan beberapa fungsi untuk menghitung urutan hari dari suatu tanggal dalam satu tahun serta menentukan sisa hari menuju akhir tahun. Fungsi `kabisat` digunakan untuk mengecek tahun kabisat, `jumlahHari` menghitung jumlah hari pada setiap bulan, dan `hariKe` menjumlahkan hari-hari dari bulan awal hingga tanggal yang dimasukkan. Hasil dari fungsi tersebut kemudian digunakan pada prosedur utama `main` untuk menampilkan hari ke berapa dan sisa hari dalam tahun tersebut.

### 2. sapi.go (Prosedur)

```go
package main

import "fmt"

const NMAX = 10000

type Arr [NMAX]int

func mengisiSapi(T *Arr, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i])
	}
}

func geserKanan(T *Arr, n int) {
	var temp int = T[n-1]

	for i := n - 1; i > 0; i-- {
		T[i] = T[i-1]
	}

	T[0] = temp
}

func cetak(T Arr, n int) {
	for i := 0; i < n; i++ {
		fmt.Print(T[i], " ")
	}
	fmt.Println()
}

func main() {
	var n, k int
	fmt.Scan(&n, &k)

	var T Arr
	mengisiSapi(&T, n)

	k = k % n

	for i := 0; i < k; i++ {
		geserKanan(&T, n)
	}

	cetak(T, n)

}
```

#### Deskripsi
Program ini menggunakan prosedur untuk menggeser elemen pada array ke kanan sebanyak nilai `k`. Nilai `k` terlebih dahulu dimodulokan dengan `n` agar tidak melebihi jumlah data sapi. Prosedur `mengisiSapi` digunakan untuk menerima seluruh data input, `geserKanan` memindahkan elemen terakhir ke posisi pertama dan menggeser elemen lainnya, sedangkan `cetak` menampilkan hasil array setelah seluruh pergeseran selesai.


## Unguided
### 1. nim.go (fungsi)
```go
package main

import "fmt"

const NMAX int = 2002

type tabNIM [NMAX]int

func cariNIM(T tabNIM, n, x int, idx *int) {
	*idx = -1
	for i := 0; i < n && *idx == -1; i++ {
		if T[i] == x {
			*idx = i
		}
	}
}

func ubahNIM(T *tabNIM, idx, baru int) {
	T[idx] = baru
}

func cetak(T tabNIM, n int) {
	for i := 0; i < n; i++ {
		fmt.Println(T[i])
	}
}

func main() {
	var T tabNIM
	var n, x, baru, idx int
	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i])
	}
	fmt.Scan(&x)

	cariNIM(T, n, x, &idx)
	if idx == -1 {
		fmt.Println("NIM tidak ditemukan dalam sistem")
	} else {
		fmt.Scan(&baru)
		fmt.Printf("Mahasiswa dengan NIM %d terdaftar pada posisi ke-%d\n", x, idx+1)
		ubahNIM(&T, idx, baru)
		fmt.Println("Daftar NIM setelah terjadi perubahan data:")
		cetak(T, n)
	}
}
```
##### Output
![Screenshot Output Unguided](https://github.com/Hanz145/alpro-11-01/blob/main/praktikum/10-fungsi/unguided/fungsi/z.output.png?raw=true)

#### Deskripsi
Program ini mencari NIM tertentu di dalam array. Prosedur `cariNIM` mencari posisi NIM dan menyimpan indeksnya melalui parameter pointer `idx`; jika NIM tidak ditemukan, nilainya tetap `-1`. Jika ditemukan, program meminta NIM pengganti, mengubah data melalui `ubahNIM`, lalu menampilkan seluruh daftar dengan `cetak`. Dalam Go, ketiganya merupakan fungsi yang tidak memiliki nilai hasil (*result*); dalam pembagian fungsi dan prosedur pada praktikum, ketiganya berperan sebagai prosedur karena melakukan aksi tanpa mengembalikan nilai secara langsung [1].

### 2.  gempa.go (prosedur)
```go
package main

import "fmt"

const NMAX int = 999

type gempa struct {
	nama      string
	tahun     int
	magnitudo float64
}

type tabGempa [NMAX]gempa

func kategori(m float64) string {
	if m < 4.0 {
		return "Minor"
	} else if m < 6.0 {
		return "Sedang"
	} else if m < 7.0 {
		return "Kuat"
	}
	return "Besar"
}

func rataMagnitudo(T tabGempa, n int) float64 {
	total := 0.0
	for i := 0; i < n; i++ {
		total += T[i].magnitudo
	}
	return total / float64(n)
}

func idxTerkuat(T tabGempa, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if T[i].magnitudo > T[idx].magnitudo {
			idx = i
		}
	}
	return idx
}

func hitungKategori(T tabGempa, n int, k string) int {
	count := 0
	for i := 0; i < n; i++ {
		if kategori(T[i].magnitudo) == k {
			count++
		}
	}
	return count
}

func main() {
	var T tabGempa
	var n int
	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].nama, &T[i].tahun, &T[i].magnitudo)
	}

	for i := 0; i < n; i++ {
		fmt.Printf("%s %d %.1f %s\n", T[i].nama, T[i].tahun, T[i].magnitudo, kategori(T[i].magnitudo))
	}
	fmt.Printf("Rata-rata magnitudo: %.2f\n", rataMagnitudo(T, n))
	k := idxTerkuat(T, n)
	fmt.Printf("Gempa terkuat: %s %d %.1f\n", T[k].nama, T[k].tahun, T[k].magnitudo)
	fmt.Printf("Jumlah gempa kategori Besar: %d\n", hitungKategori(T, n, "Besar"))
}
```
##### Output
![Screenshot Output Unguided](https://github.com/Hanz145/alpro-11-01/blob/main/praktikum/10-fungsi/unguided/prosedur/z.output.png?raw=true)

#### Deskripsi
Program ini mengolah data gempa yang dimasukkan, lalu menampilkan kategori setiap gempa, rata-rata magnitudo, data gempa terkuat, dan jumlah gempa berkategori “Besar”. Fungsi `kategori`, `rataMagnitudo`, `idxTerkuat`, dan `hitungKategori` masing-masing mengembalikan hasil berupa kategori, nilai rata-rata, indeks gempa terkuat, dan jumlah gempa. Karena fungsi-fungsi tersebut memiliki nilai hasil, program ini menggunakan fungsi dalam pengertian materi praktikum. Secara teknis, Go menyebut keduanya sebagai fungsi; fungsi yang tidak memiliki daftar nilai hasil tidak mengembalikan nilai [1].

## Referensi
1. The Go Authors. (2024). *The Go Programming Language Specification*, bagian “Function declarations”. Diakses melalui https://go.dev/ref/spec#Function_declarations
<!-- Tambahkan nomor referensi berikutnya sesuai kebutuhan -->
