package main
import "fmt"
func main() {
	fmt.Println("请输入一个整数：")
	var n int
	fmt.Scan(&n)
	if n%2 == 0 {
		fmt.Println("even")
	} else {
		fmt.Println("odd")
	}
	fmt.Println("程序结束")
}