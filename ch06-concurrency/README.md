# 第6章：并发编程 ⚡

## 学习目标
- 使用 goroutine 实现轻量级并发
- 使用 channel 进行协程通信
- 处理并发安全性问题
- 避免数据竞争

## 核心概念

### goroutine
`go` 关键字创建协程：轻量级线程，调度开销极小

### channel
- 有缓冲和无缓冲通道
- 发送 `ch <- value`，接收 `value := <-ch`
- 关闭通道：`close(chan)`

### select 语句
多路复用，处理多个 channel

### sync 包
- `sync.Mutex` 互斥锁
- `sync.WaitGroup` 等待组
- 原子操作和 once 机制

## 并发原则
"不要通过共享内存来通信，而应通过通信来共享内存"