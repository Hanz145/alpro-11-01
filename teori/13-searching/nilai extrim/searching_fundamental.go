package main
import "fmt"
const nmax = 1000
type TabInt [nmax]int

func mimnimum(data []int) int{
	min := data[0]
	loop := 0
	for loop < nmax{
		if data[loop] < data[min]{
			min = data[loop]
		}
		loop++
	}
	return min
}

func main(){
	var data = TabInt{18, 7, 25, 7, 12, 31}
	n := 6
	aktif := data[n:]

	fmt.Println("Jumlah Data Pada Variabel Aktif Adalah ", len(aktif))
	fmt.Println("Data Aktif ", aktif)
	fmt.Println(mimnimum(aktif))
}