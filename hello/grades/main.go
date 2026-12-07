package main

import "fmt"

// scoreToGrade 把百分制分数转换成等级
func scoreToGrade(score int) string {
	if score >= 90 {
		return "优秀"
	} else if score >= 60 {
		return "及格"
	}
	return "不及格"
}

func main() {
	name := "小明"

	scores := []int{92, 78, 55, 66, 88}

	total := 0
	for _, s := range scores {
		total += s
	}
	average := total / len(scores)

	fmt.Println(name, "的平均分是", average)
	fmt.Println("平均等级:", scoreToGrade(average))

	for i, s := range scores {
		fmt.Printf("第 %d 门课: %d 分, 等级 %s\n", i+1, s, scoreToGrade(s))
	}
}
