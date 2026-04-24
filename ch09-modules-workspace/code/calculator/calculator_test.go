package calculator

import (
	"testing"
	"github.com/stretchr/testify/assert"
)

func TestCalculatorBasicOperations(t *testing.T) {
	calc := New()
	
	tests := []struct {
		name     string
		op       func(int, int) int
		arg1     int
		arg2     int
		expected int
	}{
		{"Add", calc.Add, 5, 3, 8},
		{"Subtract", calc.Subtract, 10, 4, 6},
		{"Multiply", calc.Multiply, 7, 6, 42},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.op(tt.arg1, tt.arg2)
			assert.Equal(t, tt.expected, got, "%s 操作失败", tt.name)
		})
	}
}

func TestCalculatorDivide(t *testing.T) {
	calc := New()

	t.Run("正常除法", func(t *testing.T) {
		result, err := calc.Divide(10, 2)
		assert.NoError(t, err)
		assert.Equal(t, 5.0, result)
	})

	t.Run("除以零", func(t *testing.T) {
		_, err := calc.Divide(5, 0)
		assert.Error(t, err)
		assert.Equal(t, "不能除以零", err.Error())
	})
}

func TestCalculatorHistory(t *testing.T) {
	calc := New()
	
	calc.Add(1, 2)
	calc.Multiply(3, 4)
	
	assert.Len(t, calc.GetHistory(), 2)
	assert.Contains(t, calc.GetHistory()[0], "1 + 2 = 3")
	assert.Contains(t, calc.GetHistory()[1], "3 * 4 = 12")
	
	calc.Reset()
	assert.Len(t, calc.GetHistory(), 0)
}

// BenchmarkCalculatorAdd 基准测试加法性能
func BenchmarkCalculatorAdd(b *testing.B) {
	calc := New()
	for i := 0; i < b.N; i++ {
		calc.Add(i, i)
	}
}