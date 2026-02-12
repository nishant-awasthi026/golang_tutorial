package main
import "fmt"

func main(){
	const age int = 25 //single const
	const(             //multi const
		port = 5000
		host = "localhost"
	)
	fmt.Println(age,port,host)
}