# 第8章：测试开发 🧪

## 学习目标
- 编写单元测试
- 使用表驱动测试
- 性能基准测试
- 使用 testify 断言库

## 核心概念

### 测试文件命名
- 测试文件名：`xxx_test.go`
- 测试函数：`func TestXxx(t *testing.T)`
- 基准测试：`func BenchmarkXxx(b *testing.B)`

### go test 命令
- `go test` - 运行测试
- `go test -v` - 详细输出
- `go test -bench` - 运行基准测试
- `go test -cover` - 覆盖率

### 测试断言
```go
if got != want {
    t.Errorf("Sum(%d, %d) = %d; want %d", a, b, got, want)
}
```

## 测试原则
- 测试短小专注
-  Arrange-Act-Assert 模式
- 表驱动测试处理多组用例