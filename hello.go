package main

import "fmt"

const PI = 3.14
var (
    a int = 10
    b int
)
func main(){
    b = 20

    var c int
    c = a + b
    fmt.Printf("Sum of a and b is: %v %T\n", c,c)
    fmt.Printf("Value of PI is: %v %T\n", PI,PI)
}