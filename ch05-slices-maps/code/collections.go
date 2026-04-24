package main

import "fmt"

func main() {
	// 创建切片
	numbers := []int{3, 1, 4, 1, 5, 9}
	fmt.Printf("原始切片: %v (长度: %d)\n", numbers, len(numbers))
	
	// 动态添加元素
	numbers = append(numbers, 2, 6)
	fmt.Println("添加元素后:", numbers)
	
	// 切片操作
	part := numbers[2:5]
	fmt.Println("切片[2:5]:", part)
	
	// 创建映射 - 单词计数器
	words := []string{"hello", "world", "hello", "go", "world"}
	wordCount := make(map[string]int)
	
	for _, word := range words {
		wordCount[word]++
	}
	fmt.Println("单词计数:", wordCount)
	
	// 模拟成绩管理
	grades := map[string]float64{
		"张三": 92.5,
		"李四": 87.0,
		"王五": 95.5,
	}
	
	// 添加新成绩
	grades["赵六"] = 100.0
	
	// 遍历映射
	fmt.Println("\n成绩列表:")
	for name, grade := range grades {
		fmt.Printf("  %s: %.1f分\n", name, grade)
	}
	
	// 平均值计算
	sum := 0.0
	count := len(grades)
	for _, grade := range grades {
		sum += grade
	}
	fmt.Printf("平均成绩: %.2f\n", sum/float64(count))
}