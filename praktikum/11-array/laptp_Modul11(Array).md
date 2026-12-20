# <h1 align="center">Tugas Pendahuluan Modul 11 - Array</h1>
<p align="center">Reihan - 109092600002</p>

### 1. pelamar.go
```go
package main
import "fmt"

const NMAX = 100
type applicant struct {
	id, name     string
	testGrade    float64
	testDuration int
}

type applicanTab [NMAX]applicant

func salinLolos(A applicanTab, n int, batas float64, B *applicanTab, m *int) {
	*m = 0
	for i := 0; i < n; i++ {
		if A[i].testGrade >= batas {
			B[*m] = A[i]
			*m++
		}
	}
}

func rataDurasi(B applicanTab, m int) float64 {
	total := 0
	for i := 0; i < m; i++ {
		total += B[i].testDuration
	}
	return float64(total) / float64(m)
}

func cetakData(A applicanTab, n int) {
	for i := 0; i < n; i++ {
		fmt.Printf("%s %s %.1f %d\n", A[i].id, A[i].name, A[i].testGrade, A[i].testDuration)
	}
}

func main() {
	var A, B applicanTab
	var n, m int
	var batas float64
	var id string

	for {
		if _, err := fmt.Scan(&id); err != nil || id == "END" {
			break
		}
		var p applicant
		p.id = id
		fmt.Scan(&p.name, &p.testGrade, &p.testDuration)
		if n < NMAX {
			A[n] = p
			n++
		}
	}
	fmt.Scan(&batas)

	salinLolos(A, n, batas, &B, &m)

	fmt.Println("Data awal:")
	cetakData(A, n)

	fmt.Printf("Pelamar lolos (nilai >= %.1f):\n", batas)
	if m == 0 {
		fmt.Println("Tidak ada pelamar yang lolos")
	} else {
		cetakData(B, m)
		fmt.Printf("Jumlah pelamar lolos: %d\n", m)
		fmt.Printf("Rata-rata durasi: %.2f menit\n", rataDurasi(B, m))
	}
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](https://github.com/Hanz145/alpro-11-01/blob/main/praktikum/10-fungsi/tp/prosedur/soal-1/z.output.png?raw=true)


#### Deskripsi
Program di atas berfungsi untuk membuat tab mahasiswa yang di masukan sesuai dengan input pertama, lalu pada input terakhir berfungsi untuk mencari nama mahasiswa yang telah terdaftar. Kode ini juga menampilkan banyaknya murid dengan huruf depan yang sama.

### 2. nama.go
```go
package main
import "fmt"

const NMAX = 9999
type arrString [NMAX]string

func bacaData(A *arrString, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

func cetakData(A arrString, n int) {
	for i := 0; i < n; i++ {
		if i > 0 {
			fmt.Print(", ")
		}
		fmt.Print(A[i])
	}
	fmt.Println(".")
}

func sisipData(A *arrString, n *int, p int, x string) {
	for i := *n; i > p-1; i-- {
		A[i] = A[i-1]
	}
	A[p-1] = x
	*n++
}

func hapusData(A *arrString, n *int, q int) {
	for i := q - 1; i < *n-1; i++ {
		A[i] = A[i+1]
	}
	*n--
}

func main() {
	var A arrString
	var n, p, q int
	var x string

	fmt.Scan(&n)
	bacaData(&A, n)
	fmt.Scan(&p, &x)
	fmt.Scan(&q)

	fmt.Print("Data awal: ")
	cetakData(A, n)

	sisipData(&A, &n, p, x)
	fmt.Print("Setelah penyisipan: ")
	cetakData(A, n)

	hapusData(&A, &n, q)
	fmt.Print("Setelah penghapusan: ")
	cetakData(A, n)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](https://github.com/Hanz145/alpro-11-01/blob/main/praktikum/10-fungsi/tp/prosedur/soal-2/z.output.png?raw=true)


#### Deskripsi
Program di atas berfungsi untuk menncari tahun kelahiran penduduk yang telah di masukan ke dalam data. Program juga menampilkan umur tertua dan termuda yang ada di dalam data.

## Kesimpulan
Fungsi dan prosedur berfungsi untuk membuat kode lebih mudah di pahami dan tidak menumpuk di fungsi utama.