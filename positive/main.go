package main
import "fmt"
func main() {
	fmt.Println("请输入一个整数：")
	var n int
	fmt.Scan(&n)
	if n > 0 {
		fmt.Println("positive")
	} else if n < 0 {
		fmt.Println("negative")
	} else {
		fmt.Println("zero")
	}
	fmt.Println("程序结束")
}