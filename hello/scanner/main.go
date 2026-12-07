package main 
import "fmt"
func main() {
	var name string
	fmt.Print("你叫什么？")
	fmt.Scan(&name)
	fmt.Printf("你好，%s!\n",name)
}