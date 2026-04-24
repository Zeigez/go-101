package main

import (
	"errors"
	"fmt"
	"strconv"
)

// 自定义错误类型
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("字段 %s: %s", e.Field, e.Message)
}

// 字符串转数字，可能出错
func stringToInt(s string) (int, error) {
	if s == "" {
		return 0, &ValidationError{Field: "number", Message: "不能为空字符串"}
	}
	
	num, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("转换字符串 "%s" 失败: %w", s, err)
	}
	return num, nil
}

// 除法运算，处理除以零
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("除数不能为零")
	}
	return a / b, nil
}

// 年龄验证函数
func validateAge(age int) error {
	if age < 0 {
		return &ValidationError{Field: "age", Message: "年龄不能为负数"}
	}
	if age > 150 {
		return &ValidationError{Field: "age", Message: "年龄太离谱"}
	}
	return nil
}

func main() {
	fmt.Println("=== 错误处理示例 ===")
	
	// 演示字符串转换错误
	if num, err := stringToInt("abc"); err != nil {
		fmt.Printf("❌ 错误: %v\n", err)
	} else {
		fmt.Printf("✅ 转换结果: %d\n", num)
	}
	
	// 演示除法错误
	if result, err := divide(10, 0); err != nil {
		fmt.Printf("❌ 除法错误: %v\n", err)
	} else {
		fmt.Printf("✅ 除法结果: %.2f\n", result)
	}
	
	// 使用正确的值
	if num, err := stringToInt("42"); err == nil {
		fmt.Printf("✅ 成功转换: %d\n", num)
	}
	
	// 演示链接err信息
	var inputAge int = -5
	if err := validateAge(inputAge); err != nil {
		fmt.Printf("❌ 年龄验证失败: %v\n", err)
	}
	
	// 使用正确的年龄
	err := validateAge(25)
	if err != nil {
		fmt.Printf("❌ 年龄验证: %v\n", err)
	} else {
		fmt.Println("✅ 年龄验证通过")
	}
}