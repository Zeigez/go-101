# 第7章：错误处理与panic ⚠️

## 学习目标
- 使用 error 接口 返回和处理错误
- 区分 error 与 panic 的使用场景
- 使用 recover 处理 panic
- 实现优雅的错误链

## 核心概念

### error 接口
```go
type error interface {
    Error() string
}
```

### 错误处理模式
- 返回最后一个 error
- 采用 `(value, error)` 返回值模式
- 尽早检查错误

### panic 与 recover
- panic：程序出现不可恢复的程序
- recover：捕获 panic 并恢复
- 只用于真正意外的情况

## 最佳实践
- 错误应该被处理和呈现给用户
- 不要忽略错误，除非明确知道原因
- 使用上下文包装错误信息