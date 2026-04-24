# 练习：完整测试套件 📊

## 任务
为数学工具包创建完整的测试套件，包含：

### 1. 测试目标
完成 `mathutils_test.go` 测试文件，为以下函数编写测试：
- `Add`, `Subtract`, `Multiply`, `Divide`
- `Factorial`, `IsPrime`, `Average`, `Abs`

### 2. 测试用例设计
每个函数需要覆盖：
- **正常输入** - 边界值
- **异常输入** - 零值、负数、大数值
- **极限情况** - 最大int值、最小int值

### 3. 测试覆盖率目标
- **行覆盖率** >= 90%
- **分支覆盖率** >= 80%
- **条件组合** 完全覆盖

### 4. 测试辅助工具
定义测试辅助函数：
1. `assertEqual(t Testing.T, got, want interface{})` - 断言相等
2. `assertError(t Testing.T, err error)` - 断言错误
3. `benchmarkComplex(b Benchmark.B, fn func())` - 基准测试辅助

### 5. 性能基准测试
为以下函数创建基准测试：
- `Factorial(100)` - 大数阶乘
- `IsPrime(10007)` - 质数检查
- `Average(1000, 2000)` - 平均值计算

### 6. 测试数据结构
创建测试数据结构：

```go
type TestCase struct {
	desc     string // 测试描述
	inputA   int
	inputB   int   
	expected int
	expected float64  // 对于平均值计算
}

type DivisionTestCase struct {
	a, b     int
	expectedQ int
	expectedR int
	expectedErr bool
}
```

### 7. 特殊测试场景
1. **并发测试** - 测试并发访问数学包
2. **稳定性测试** - 长时间运行测试
3. **边界测试** - 一般整型边界值
4. **文档测试** - 使用 Example 进行文档测试

### 8. 测试命令和输出目标

```bash
go test -v               # 详细输出
                                   
go test -cover          # 覆盖率
                                      
go test -bench .        # 基准测试
                                   
go test -run Example          # 运行示例
```

### 9. 测试输出格式
确保 `go test -v` 的输出类似于：
```
=== RUN   TestAdd
=== RUN   TestAdd/1+2
=== RUN   TestAdd/zero_addition
=== RUN   TestAdd/negative_numbers
=== RUN   TestAdd/large_numbers
--- PASS: TestAdd (0.00s)
    --- PASS: TestAdd/1+2 (0.00s)
    --- PASS: TestAdd/zero_addition (0.00s)
    --- PASS: TestAdd/negative_numbers (0.00s)
    --- PASS: TestAdd/large_numbers (0.00s)
=== RUN   TestIsPrime
--- PASS: TestIsPrime (0.00s)
...                       
PASS
ok   	你的模块路径	0.012s
coverage: 95.6% of statements
```

### 10. 进阶挑战
1. **子测试** - 使用 t.Run() 创建嵌套子测试
2. **测试清理** - 使用 t.Cleanup() 函数清理测试资源
3. **并发测试** - 使用 t.Parallel() 并发运行测试
4. **测试工具** - 创建自定义断言库

## 运行验证
确保以下命令都能正确执行：
```bash
cd go-101/ch08-testing/code/
go mod init yourmodule
go test -v

# 性能测试
go test -bench .

# 覆盖率测试
go test -cover
```