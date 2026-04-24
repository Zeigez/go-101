package code

import (
	"testing"
)

// TestAdd 测试加法函数
func TestAdd(t *testing.T) {
	tests := []struct {
		a, b int
		want int
	}{
		{1, 2, 3},
		{0, 0, 0},
		{-1, 1, 0},
		{-5, -3, -8},
		{100, 200, 300},
	}

	for _, tt := range tests {
		got := Add(tt.a, tt.b)
		if got != tt.want {
			t.Errorf("Add(%d, %d) = %d; want %d", tt.a, tt.b, got, tt.want)
		}
	}
}

// TestDivide 测试除法函数的错误处理
func TestDivide(t *testing.T) {
	tests := []struct {
		a, b    int
		wantQ   int
		wantR   int
		wantErr bool
	}{
		{10, 3, 3, 1, false},
		{20, 4, 5, 0, false},
		{10, 0, 0, 0, true},
		{-10, 3, -3, -1, false},
	}

	for _, tt := range tests {
		q, r, err := Divide(tt.a, tt.b)
		
		if tt.wantErr {
			if err == nil {
				t.Errorf("Divide(%d, %d) expected error but got none", tt.a, tt.b)
			}
		} else {
			if err != nil {
				t.Errorf("Divide(%d, %d) unexpected error: %v", tt.a, tt.b, err)
			}
			if q != tt.wantQ || r != tt.wantR {
				t.Errorf("Divide(%d, %d) = %d, %d; want %d, %d", tt.a, tt.b, q, r, tt.wantQ, tt.wantR)
			}
		}
	}
}

// TestAbs 测试绝对值函数
func TestAbs(t *testing.T) {
	tests := []struct {
		input int
		want  int
	}{
		{5, 5},
		{-5, 5},
		{0, 0},
		{-100, 100},
	}

	for _, tt := range tests {
		if got := Abs(tt.input); got != tt.want {
			t.Errorf("Abs(%d) = %d; want %d", tt.input, got, tt.want)
		}
	}
}

// TestFactorial 测试阶乘函数
func TestFactorial(t *testing.T) {
	tests := []struct {
		input int
		want  int
	}{
		{0, 1},
		{1, 1},
		{2, 2},
		{5, 120},
		{-1, 0},
	}

	for _, tt := range tests {
		if got := Factorial(tt.input); got != tt.want {
			t.Errorf("Factorial(%d) = %d; want %d", tt.input, got, tt.want)
		}
	}
}

// TestIsPrime 测试质数检查函数
func TestIsPrime(t *testing.T) {
	tests := []struct {
		input int
		want  bool
	}{
		{1, false},
		{2, true},
		{3, true},
		{4, false},
		{5, true},
		{9, false},
		{11, true},
		{25, false},
	}

	for _, tt := range tests {
		if got := IsPrime(tt.input); got != tt.want {
			t.Errorf("IsPrime(%d) = %v; want %v", tt.input, got, tt.want)
		}
	}
}

// BenchmarkFactorial 测试阶乘函数性能
func BenchmarkFactorial(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Factorial(15) // 测试较大数字的性能
	}
}

// BenchmarkIsPrime 测试质数检查性能
func BenchmarkIsPrime(b *testing.B) {
	// 测试更大的数字
	testValue := 2147483647 // 大质数
	for i := 0; i < b.N; i++ {
		IsPrime(testValue)
	}
}

// ExampleAdd 提供示例用法 - *CLI* can render
func ExampleAdd() {
	fmt.Println(Add(3, 4))
	// Output: 7
}

// ExamplePlayer 提供结构体示例 - *CLI* can render  
func ExamplePlayer() {
	p := &Person{Name: "张三", Age: 30}
	fmt.Printf("姓名: %s"，p.Name)
	// Output: 姓名: 张三
}