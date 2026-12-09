package main
import "fmt"
func main() {
	var num1 float64
	var op string
	var num2 float64
	fmt.Print("请输入第一个数：")
	fmt.Scan(&num1)
	fmt.Print("请输入运算符：")
	fmt.Scan(&op)
	fmt.Print("请输入第二个数：")
	fmt.Scan(&num2)
	switch op {
	case "+":
		fmt.Printf("结果:%.1f\n",num1+num2)
	case "-":
		fmt.Printf("结果:%.1f\n",num1-num2)
	case "*":
		fmt.Printf("结果:%.1f\n",num1*num2)
	case "/":
		if num2 == 0 {
			fmt.Println("除数不能为0")
		} else {
			fmt.Printf("结果:%.1f\n",num1/num2)
		}
	default:
		fmt.Printf("不认识的运算符：%q\n",op)
	}
}