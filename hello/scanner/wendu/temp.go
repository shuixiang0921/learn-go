package main
import "fmt"
func main() {
	var c float64
	fmt.Print("输入摄氏度")
	fmt.Scan(&c)
	f := c * 9 / 5 + 32
	fmt.Printf("%.1f摄氏度=%.1f华氏度\n",c,f)
}