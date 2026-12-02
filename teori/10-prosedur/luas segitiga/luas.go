package main
import "fmt"

func luasSegitiga(alas, tinggi int, luas *float32){
	*luas = float32(alas)*float32(tinggi)*1.0/2.0
}

func main(){
	var alas, tinggi, n int
	var luas float32

	fmt.Scan(&n)
	for loop := 0; loop < n; loop++ {
		fmt.Print("Masukan luas dan alas: ")
		fmt.Scan(&alas, &tinggi)
		luasSegitiga(alas, tinggi, &luas)
		fmt.Println("Luas = ",luas)
	}
}