package main
import "fmt"
func main() {
	a := 2
	b := 3.5
	c := float64(a) + b 
	d := int(c)
	fmt.Println(c,d)
}