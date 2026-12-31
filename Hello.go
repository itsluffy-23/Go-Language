package main

import "fmt"  // formatting 

func main() {
    
    fmt.Println("Hello World")
    
    var age int = 19 // explicit type dena 
    
    name := "aryan"  // implicit type 
    marks := 95.5

    fmt.Println(age)
    fmt.Println(name)
    fmt.Println(marks)
    
    if (18>=20){
        fmt.Println("what")
    }else{
        fmt.Println("idk man")
    }
    
    for i:=1 ;i<=5;i++ {
        fmt.Println(i)
    }
    
}
