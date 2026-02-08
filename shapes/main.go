//main.go
package main

import (
    "fmt"
)

func main() {
    r := Rectangle{Width: 4, Height: 5}
    c := Circle{Radius: 3}
    t := Triangle{Base: 6, Height: 5}

    fmt.Printf("Rectangle area: %.2f, perimeter: %.2f\n", r.Area(), r.Perimeter())
    fmt.Printf("Circle area: %.2f, perimeter: %.2f\n", c.Area(), c.Perimeter())
    fmt.Printf("Triangle area: %.2f, perimeter: %.2f\n", t.Area(), t.Perimeter())

    fmt.Println("\nScaling rectangle by factor of 2...")
    r.Scale(2)

    fmt.Printf("New rectangle area: %.2f, perimeter: %.2f\n", r.Area(), r.Perimeter())
}