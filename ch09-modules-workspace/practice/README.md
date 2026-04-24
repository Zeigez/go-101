# 实践：创建可重用工具库 🔧

## 任务目标
创建一个名为 `goutils` 的实用工具模块，并发布到 GitHub 作为演示模块。

## 模块结构:excuses:
创建 `goutils` 工具库，包含以下功能：

### 1. 包结构
```
goutils/
├── go.mod
├── validate/
│   ├── credit.go       // 验证函数
│   └── credit_test.go
├── stringutil/
│   ├── strings.go      // 字符串处理
│   └── strings_test.go
├── transform/
│   ├── datetime.go     // 时间转换
│   └── datetime_test.go  
├── crypto/
│   ├── hash.go         // 哈希运算
│   └── hash_test.go
├── README.md
├── examples/
│   └── main.go         // 使用示例
└── LICENSE
```

### 2. 功能模块

#### 验证包 (validate)
- 手机号格式验证: `IsPhone(phone string) bool`
- 邮箱格式验证: `IsEmail(email string) bool`
- 身份证号验证: `IsID(id string) bool`
- 年龄范围验证: `IsAgeRange(age int, min, max int) bool`

#### 字符串工具 (stringutil)
- 字符串反转: `Reverse(s string) string`
- 提取中文: `ExtractChinese(s string) string`
- 去除空格: `RemoveSpaces(s string) string`
- 重复拼接: `Repeat(s string, count int) string`

#### 时间转换 (transform)
- 时间戳转时间: `TimestampToTime(ts int64) time.Time`
- 格式化时间: `FormatTime(t time.Time, layout string) string`
- 计算年龄: `CalculateAge(birthTime time.Time) int`
- 两时间差: `TimeDiff(t1, t2 time.Time) string`

#### 哈希工具 (crypto)
- MD5哈希: `MD5(data string) string`
- SHA256哈希: `SHA256(data string) string`
- 生成唯一ID: `GenerateUUID() string`
- 简单掩码: `Mask(input string, visibleChars int) string`

### 3. 模块初始化
```bash
cd go-101/ch09-modules-workspace/
mkdir -p goutils/{validate,stringutil,transform,crypto,examples}
cd goutils
go mod init github.com/username/goutils
```

### 4. 创建核心文件
#### goutils/go.mod
```go
module github.com/username/goutils

go 1.21
```

### 5. 验证包实现示例
#### validate/phone.go
```go
package validate

import "regexp"

var phoneRegex = regexp.MustCompile(`^1[3-9]\d{9}$`)

func IsPhone(phone string) bool {
    return phoneRegex.MatchString(phone)
}
```

#### validate/phone_test.go
```go
package validate

import "testing"

func TestIsPhone(t *testing.T) {
    tests := []struct{
        phone string
        want bool
    }{
        {"13800138000", true},
        {"15012345678", true},
        {"11011011011", false},
        {"invalid", false},
    }
    
    for _, tt := range tests {
        if got := IsPhone(tt.phone); got != tt.want {
            t.Errorf("IsPhone(%s) = %v; want %v", tt.phone, got, tt.want)
        }
    }
}
```

### 6. 使用示例
#### examples/main.go
```go
package main

import (
    "fmt"
    "github.com/username/goutils/validate"
    "github.com/username/goutils/stringutil"
    "github.com/username/goutils/transform"
)

func main() {
    fmt.Println("=== Go工具库使用示例 ===")
    
    // 验证手机号
    fmt.Println("手机号验证:", validate.IsPhone("13800138000"))
    
    // 字符串处理
    fmt.Println("反转字符串:", stringutil.Reverse("hello你好"))
    
    // 时间转换
    fmt.Println("当前时间:", transform.FormatTime(time.Now(), "2006-01-02 15:04:05"))
}
```

## 测试和验证流程
1. 功能完整性验证
2. 单元测试覆盖率 >= 80%
3. 代码风格和格式检查
4. 示例代码可正确运行

## 发布步骤摘要（简化版）
1. 初始化 Git 仓库
2. 代码推送至 GitHub
3. 标记版本: `git tag v1.0.0`
4. 推送标签: `git push origin v1.0.0`

## 用户引用方式
作为未来使用者：
```bash
go get github.com/username/goutils
```

这个练习重点展示 Go 模块创建、包组织、测试开发完整流程。