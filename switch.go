package main

import "fmt"

func main(){
	var i = 2
	switch i {
	case 1: fmt.Print(i)
	case 2: fmt.Print(i)
	default: fmt.Print(i)
	}
	
	// switch trong go tương tự trog java, nhưng mạnh nhất là cho phép so sánh kiểu dữ liệu tương tự instance of
	whatAmI := func(i interface{}) {
        switch t := i.(type) {
        case bool:
            fmt.Println("I'm a bool")
        case int:
            fmt.Println("I'm an int")
        default:
            fmt.Printf("Don't know type %T\n", t)
        }
    }
}
