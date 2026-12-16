package main

import "fmt"

const NMAX = 1000
type TabArray [NMAX]int

func cariModus(A TabArray, n int){
	var count [NMAX]int
	for loop := 0; loop < n; loop++{
		fmt.Scan(&A[loop])
	}

	for loop1 := 0; loop1 < n ; loop1++{
		for loop2 := 0; loop2 < n-1; loop2++{
			if A[loop1] == A[loop2 + 1]{
			count[loop1]++
			}
		}
	}
	max := -99
	var modus int
	for loop := 0; loop < n; loop++{
		if count[loop] != 0{
			for loop2 := 0; loop2 < n; loop2++{
				
				if count[loop2] > max{
					max = count[loop2]
					modus = A[loop2]
				}
			}
			fmt.Println("Modus : ",modus)
			fmt.Println("frekuensi kemunculan : ",max)
			
			break
		} else {
			fmt.Print("array bilangan tidak memiliki modus")
		}
	}
}

func main(){
	var n int
	var array TabArray

	fmt.Scan(&n)
	cariModus(array, n)
}