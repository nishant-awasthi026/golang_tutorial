package main
import "fmt"

func main(){
	// for -> only construct in go for looop
	i:=1
	for i<=3{
		fmt.Println(i)
		i++
	}

	//infinte loop
	// for{
	// 	Println(i)
	// }

	//classic for loop
	for i:=4; i<=8;i++{
		fmt.Println(i)
	}

	//range
	for i:= range 3{
		fmt.Println(i)
	}
}