package main

import "fmt"

// 加法函数
func add(a, b int) int {
	return a + b
}

// 多返回值示例：计算极值
func minMax(a, b int) (min, max int) {
	if a < b {
		min, max = a, b
	} else {
		min, max = b, a
	}
	return // 命名返回值可以直接return
}

// 递归斐波那契
func fib(n int) int {
	if n <= 1 {
		return n
	}
	return fib(n-1) + fib(n-2)
}

func main() {
	fmt.Printf("3 + 5 = %d\n", add(3, 5))
	
	min, max := minMax(7, 3)
	fmt.Printf("最小值: %d, 最大值: %d\n", min, max)
	
	// 打印斐波那契前5个数
	fmt.Print("斐波那契数列: ")
	for i := 0; i < 5; i++ {
		fmt.Printf("%d ", fib(i))
	}
	fmt.Println()
}