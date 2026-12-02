package main
import "fmt"

func add(a, b int32) int32{ //function
	return a + b
}

func makan(){ //prosedur
	fmt.Println("Saya Lapar")
	fmt.Println("Saya Mengambil Piring")
	fmt.Println("Saya Mengambil Nasi Dan Lauk")
	fmt.Println("Saya Makan")
}

func main(){
	fmt.Println(add(2,3)) //cara memanggil function
	makan() //cara memanggil prosedur
}