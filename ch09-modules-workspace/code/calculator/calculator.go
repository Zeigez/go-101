package calculator

import "errors"

// Calculator 提供基础计算功能
type Calculator struct {
	history []string // 计算历史记录
}

// New 创建新的计算器实例
func New() *Calculator {
	return &Calculator{
		history: make([]string, 0),
	}
}

// Add 加法计算并记录历史
func (c *Calculator) Add(a, b int) int {
	result := a + b
	c.history = append(c.history, fmt.Sprintf("%d + %d = %d", a, b, result))
	return result
}

// Subtract 减法计算
func (c *Calculator) Subtract(a, b int) int {
	result := a - b
	c.history = append(c.history, fmt.Sprintf("%d - %d = %d", a, b, result))
	return result
}

// Multiply 乘法计算
func (c *Calculator) Multiply(a, b int) int {
	result := a * b
	c.history = append(c.history, fmt.Sprintf("%d * %d = %d", a, b, result))
	return result
}

// Divide 除法计算，带有错误处理
func (c *Calculator) Divide(a, b int) (float64, error) {
	if b == 0 {
		return 0, errors.New("不能除以零")
	}
	result := float64(a) / float64(b)
	c.history = append(c.history, fmt.Sprintf("%d / %d = %.2f", a, b, result))
	return result, nil
}

// GetHistory 获取计算历史
func (c *Calculator) GetHistory() []string {
	return c.history
}

// Reset 清除计算历史
func (c *Calculator) Reset() {
	c.history = c.history[:0]
}