package main
import (
	"fmt"
	"strings"
)
func main() {
	fmt.Println("请输入一个英文单词：")
	var word string
	fmt.Scan(&word)
	if strings.Contains(word,"bad") {
		fmt.Println("rejected")
	} else {
		fmt.Println(strings.ToUpper(word))
	}
}