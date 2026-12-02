package main
import "fmt"

const max = 999
type namateman [max]string
func masukanteman(Nama *namateman, n int ) {
	var i int
	for i = 0; i < n; i++{
		fmt.Scan(&Nama[i])
	}
}

func keluarkanteman(Nama namateman, n int){
	var i int
	for i = 0; i < n; i++{
		fmt.Println(Nama[i])
	}
}

func main(){
	var n int
	var Teman namateman
	fmt.Scan(&n)
	masukanteman(&Teman, n)
	keluarkanteman(Teman, n)
}