# 第1章：Go 环境配置 🛠️

## 学习目标
- 安装 Go 1.21+ 版本
- 配置 GOPATH 和 PATH
- 验证安装成功

## 快速开始

### 1. 安装 Go
```bash
# macOS
brew install go

# Ubuntu/Debian
sudo apt update && sudo apt install golang-go

# Windows
# 访问 https://go.dev/dl/ 下载 MSI 安装包
```

### 2. 验证安装
```bash
go version  # 应该显示 go version go1.21.x
```

### 3. 设置环境变量（可选）
```bash
export GOPATH=$HOME/go
export PATH=$PATH:$GOPATH/bin
```

## 课程代码
查看 code/ 目录中的示例程序，确保环境配置正确。