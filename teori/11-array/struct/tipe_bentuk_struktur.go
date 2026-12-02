package main
import "fmt"

type date struct{
	tanggal int
	bulan string
	tahun int32
}

func main(){
	var tgl date
	fmt.Println("Masukan tanggal, bulan, dan tahun")
	fmt.Scan(&tgl.tanggal, &tgl.bulan, &tgl.tahun)
	fmt.Println(tgl)
}