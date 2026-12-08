package main
import (
	"fmt"
	"strings"
)
func main() {
	s := "Hello world"

	parts := strings.Split(s," ")
	fmt.Println(parts)
	fmt.Println(parts[0])

	fmt.Println(strings.ToUpper(s))

	t := " hi "
	fmt.Println(t)
	fmt.Println(strings.TrimSpace(t))
}