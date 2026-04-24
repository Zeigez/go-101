# 练习：网页抓取器 🌐

## 任务
创建一个名为 `webcrawler.go` 的并发网页抓取器：

## 需求概述
模拟并发抓取多个网页，计算抓取时间，避免竞态条件。

## 主要功能

### 1. 数据结构设计
```go
// 网页信息
type WebPage struct {
    URL     string
    Content string // 模拟网页内容
    Size    int    // 内容大小
}

// 抓取结果
type CrawlResult struct {
    URL   string
    Delay time.Duration // 抓取耗时
    Error string
}
```

### 2. 实现功能
1. `crawlPage(url string) WebPage` - 模拟单个网页抓取
2. `concurrentCrawl(urls []string) []CrawlResult` - 并发抓取
3. `safeCounter()` - 原子计数器避免竞态
4. 实时监控抓取进度

### 3. 错误处理
- 处理超时（TimeoutContext）
- 处理错误的URL
- 优雅地显示错误信息

### 4. 测试URL
使用模拟的URL数据：
```
- https://example.com
- https://google.com
- https://github.com
- https://stackoverflow.com
```

## 技术要求
- 最大并发数：3个goroutine
- 单页最大延迟：2秒
- 结果存储：使用channel收集
- 错误重试：最多重试2次
- 结果排序：按耗时升序显示

## 输出格式
```
开始并发抓取...
[1/4] 抓取 https://example.com 完成 ✅ (耗时: 1.2s)
[2/4] 抓取 https://google.com 完成 ✅ (耗时: 0.8s)
[3/4] 抓取 https://github.com 完成 ✅ (耗时: 2.1s)
[4/4] 抓取 https://stackoverflow.com 完成 ✅ (耗时: 1.5s)

抓取统计:
- 成功: 4 个
- 失败: 0 个  
- 平均耗时: 1.4s
- 总耗时: 2.1s
```

## 提示
- 使用 `sync.WaitGroup` 等待所有goroutine完成
- 用 `sync.Mutex` 或 `sync/atomic` 保护共享数据
- 考虑使用 context 实现超时控制
- 使用 buffered channels 防止阻塞