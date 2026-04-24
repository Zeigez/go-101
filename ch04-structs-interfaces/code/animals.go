package main

import "fmt"

// 定义接口
type Animal interface {
	Speak() string
	Age() int
}

// 自定义类型
type Dog struct {
	Name string
	Years int
}

type Cat struct {
	Name string
	Years int
	Color string
}

// 为Dog实现接口方法
func (d Dog) Speak() string {
	return "汪! 汪!"
}

func (d Dog) Age() int {
	return d.Years
}

// 为Cat实现接口方法
func (c Cat) Speak() string {
	return "喵~ 喵~"
}

func (c Cat) Age() int {
	return c.Years
}

// 使用接口的函数
func makeAnimalSpeak(a Animal) {
	fmt.Printf("%s (%d岁) 说: %s\n", "动物", a.Age(), a.Speak())
}

func main() {
	// 创建结构体实例
	myDog := Dog{Name: "旺财", Years: 3}
	myCat := Cat{Name: "咪咪", Years: 2, Color: "黑色"}
	
	// 调用方法
	fmt.Println(myDog.Speak())
	fmt.Println(myCat.Speak())
	
	// 接口多态性
	var animals []Animal
	animals = append(animals, myDog)
	animals = append(animals, myCat)
	
	for _, animal := range animals {
		makeAnimalSpeak(animal)
	}
}