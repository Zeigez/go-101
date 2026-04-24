# 第9章：模块与工作空间 📦

## 学习目标
- 创建和管理 Go 模块
- 使用 go.mod 文件
- 理解语义化版本
- 发布和使用第三方包
- 管理依赖冲突

## 核心概念

### 模块创建
```bash
go mod init github.com/myname/myproject
```

### go.mod 文件结构
```go
module github.com/yourname/myapp

go 1.21

require (
    github.com/go-sql-driver/mysql v1.7.0
    github.com/stretchr/testify v1.8.4
)
```

### 版本管理
- 使用 semver 版本号：v1.2.3
- `go get` 安装依赖
- `go mod tidy` 清理未使用依赖

### 工作空间模式
Go 1.18+ 的工作空间支持多模块开发

## 发布流程
1. 添加标签: `git tag v1.0.0`
2. 推送标签: `git push origin v1.0.0`
3. 官网自动同步