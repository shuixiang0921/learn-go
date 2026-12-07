package main 
import "fmt"
func main() {
	var weight float64
	var height float64 
	fmt.Print("体重(kg):")
	fmt.Scan(&weight)
	fmt.Print("身高(m):")
	fmt.Scan(&height)
	var a float64
	a = weight / ( height * height )
	fmt.Printf("BMI=%.1f\n",a)
}