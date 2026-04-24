package code

import (
	"errors"
	"math"
)

// Add 减法函数测试示例
func Add(a, b int) int {
	return a + b
}

// Subtract 减法函数
func Subtract(a, b int) int {
	return a - b
}

// Multiply 计算乘积
func Multiply(a, b int) int {
	return a * b
}

// Divide 整数除法，返回商和余数
func Divide(a, b int) (int, int, error) {
	if b == 0 {
		return 0, 0, errors.New("除数不能为零")
	}
	return a / b, a % b, nil
}

// Abs 计算绝对值
func Abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// Factorial 计算阶乘（递归实现）
func Factorial(n int) int {
	if n < 0 {
		return 0 // 负数情况返回0
	}
	if n <= 1 {
		return 1
	}
	return n * Factorial(n-1)
}

// Average 计算两个数的平均值（浮点数）
func Average(a, b int) float64 {
	return float64(a+b) / 2.0
}

// IsPrime 检查是否为质数
func IsPrime(n int) bool {
	if n < 2 {
		return false
	}
	for i := 2; i <= int(math.Sqrt(float64(n))); i++ {
		if n%i == 0 {
			return false
		}
	}
	return true
}