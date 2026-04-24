package main

import "fmt"

func main() {
	// 变量声明
	var name string = "小爪"
	age := 3
	isHungry := true
	
	// 格式化输出
	fmt.Printf("名称: %s\n", name)
	fmt.Printf("年龄: %d\n", age)
	fmt.Printf("饥饿状态: %t\n", isHungry)
	
	// 条件判断
	if age > 5 {
		fmt.Println("成年了！")
	} else {
		fmt.Println("还是小宝宝")
	}
	
	// 循环展示
	for i := 1; i <= 3; i++ {
		fmt.Printf("爪击第 %d 次\n", i)
	}
}