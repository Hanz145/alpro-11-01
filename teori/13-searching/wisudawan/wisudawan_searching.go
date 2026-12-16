package main
import "fmt"
const nMAX = 1000

type wisudawan[] struct{
	nim string
	nama string
	eprt float32
	semester int8
	ipk float32
}

func minimum(nilai []float32)float32{
	min_ipk := nilai[0]
	for loop := 0; loop < len(nilai); loop++{
		if nilai[loop] < min_ipk{
			min_ipk = nilai[loop]
		}
	}
	return min_ipk
}

func max(nilai []float32)float32{
	max_eprt := nilai[0]
	for loop := 0; loop < len(nilai); loop++{
		if nilai[loop] < max_eprt{
			max_eprt = nilai[loop]
		}
	}
	return (max_eprt)
}

func rata2(){

}

func main(){
	var nilai wisudawan
	
}