package main

import (
	"fmt"
	"time"
)

// 生产者：发送数字到通道
func producer(ch chan<- int) {
	for i := 1; i <= 5; i++ {
		ch <- i
		fmt.Printf("👨‍🏭 生产了: %d\n", i)
		time.Sleep(200 * time.Millisecond)
	}
	close(ch)
}

// 消费者：从通道接收数字
func consumer(ch <-chan int, name string) {
	for num := range ch {
		fmt.Printf("🧑‍💼 消费者%s 消费了: %d\n", name, num)
		time.Sleep(400 * time.Millisecond) // 消费慢于生产
	}
}

// 并发任务示例
type Task struct {
	ID     int
	Result int
}

func worker(id int, tasks <-chan Task, results chan<- Task) {
	for task := range tasks {
		task.Result = task.ID * task.ID // 简单计算：平方
		time.Sleep(100 * time.Millisecond) // 模拟计算延迟
		fmt.Printf("🏗️ 工作协程%d 处理了任务%d\n", id, task.ID)
		results <- task
	}
}

func main() {
	// 通道通信演示
	fmt.Println("=== 生产者-消费者示例 ===")
	ch := make(chan int) // 无缓冲通道
	
	go producer(ch)
	go consumer(ch, "A")
	go consumer(ch, "B") // 多个消费者并发
	
	time.Sleep(3 * time.Second)
	
	// 工作池示例
	fmt.Println("=== 工作池示例 ===")
	tasks := make(chan Task, 10)
	results := make(chan Task, 10)
	
	// 启动3个工作协程
	for w := 1; w <= 3; w++ {
		go worker(w, tasks, results)
	}
	
	// 生产10个任务
	for i := 1; i <= 10; i++ {
		tasks <- Task{ID: i}
	}
	close(tasks)
	
	// 收集结果
	for range 10 {
		result := <-results
		fmt.Printf("✅ 任务%d 完成，结果: %d\n", result.ID, result.Result)
	}
	
	fmt.Println("🎉 所有任务完成！")
}