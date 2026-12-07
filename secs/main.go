package main
import "fmt"
func main() {
	var secs int
	fmt.Print("请输入总秒数：")
	fmt.Scan(&secs)
	minutes := secs / 60
	rest := secs % 60
	fmt.Printf("%d分%d秒\n",minutes,rest)
	fmt.Printf("%t\n",secs%2 == 0)
}