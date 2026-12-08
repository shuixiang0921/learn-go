package main
import "fmt"
func main() {
	fmt.Println("请输入一个整数：")
	var n int
	fmt.Scan(&n)
	switch n {
	case 1:
		fmt.Println("one")
	case 2:
		fmt.Println("two")
	default:
		fmt.Println("many")
	}
	fmt.Println("程序结束")
}