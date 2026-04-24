# 练习：文件验证器 📂

## 任务
创建一个名为 `filevalidate.go` 的文件验证工具，演示错误处理和验证：

## 核心功能

### 1. 错误类型定义
```go
// FileNotFoundError - 文件找不到
type FileNotFoundError struct {
	Filename string
}

// FilePermissionError - 权限不足
type FilePermissionError struct {
	Filename string
}

// FileSizeError - 文件大小异常
type FileSizeError struct {
	Filename string
	Size     int64
	MaxSize  int64
}
```

### 2. 验证功能
实现以下验证函数：

1. `validatePath(path string) error` - 验证路径有效性
2. `validateSize(path string, maxSize int64) error` - 验证文件大小
3. `validateContent(path string) (*FileInfo, error)` - 读取并分析文件内容
4. `validateBatch(files []string) []ValidationResult` - 批量验证

### 3. 数据结构
```go
type FileInfo struct {
	Name      string
	Size      int64
	Lines     int
	Words     int
	Hash      string
	Errors    []string
}

type ValidationResult struct {
	Filename string
	Valid    bool
	Info     *FileInfo
	Error    error
}
```

## 验证规则
1. 路径必须存在且为文件**
2. 文件大小不能超过 **1MB** (1024*1024 字节)**
3. 排除隐藏文件（以 . 开头）**
4. 忽略目录**
5. ASCII 文本文件（简单验证）**

## 测试场景
需要验证以下文件：
- `test1.txt` (正常文件)
- `large_file.txt` (超过1MB)
- `.hidden.txt` (隐藏文件)
- `nonexistent.txt` (不存在文件)
- `mydir/` (目录)
- `test2.txt` (正常文件)

## 输出格式
```
=== 文件验证报告 ===
📄 test1.txt
 ✅ 路径有效
 ✅ 大小 512K < 1MB
 ✅ 包含 100 行，500 单词
 校验: sha256-abc123

⚠️  large_file.txt
 ❌ 文件过大: 2MB > 1MB

❌ .hidden.txt
 ❌ 隐藏文件，跳过

❌ nonexistent.txt
 ❌ 文件不存在: stat nofile.txt: no such file or directory

📁 mydir/
 📝 检测到目录，跳过

📄 test2.txt
 ✅ 文件验证通过

汇总: 4个文件通过，2个失败
```

## 进阶要求
1. **错误上下文处理** - 错误信息包含详细的line信息
2. **重试机制** - 失败的验证可以重试3次
3. **并发验证** - 支持使用goroutines并发验证多个文件
4. **结果缓存** - 相同的文件验证结果可以缓存，避免重复读取

## 提示
- 使用 `os.Stat()` 获取文件信息
- 使用 `bufio.Scanner` 逐行读取文件
- 用 `sync.Mutex` 保护并发访问
- 考虑使用 `atomic` 包进行原子操作