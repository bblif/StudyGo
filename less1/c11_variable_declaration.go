package main

import "fmt"

func exampleC11() {
	// 1. 变量声明 (var)
	// 使用 var 关键字声明变量是Go语言中最基本的变量声明方式。
	// 它可以用于在函数内部或函数外部声明变量。

	// 1.1. 声明单个变量
	var age int                     // 声明一个名为 age 的 int 类型变量
	fmt.Println("默认零值 - age:", age) // 输出：默认零值 - age: 0

	var name string                   // 声明一个名为 name 的 string 类型变量
	fmt.Println("默认零值 - name:", name) // 输出：默认零值 - name: ""

	var isStudent bool                          // 声明一个名为 isStudent 的 bool 类型变量
	fmt.Println("默认零值 - isStudent:", isStudent) // 输出：默认零值 - isStudent: false

	// 1.2. 声明并初始化变量
	var count int = 10 // 声明一个 int 类型变量 count 并初始化为 10
	fmt.Println("初始化变量 - count:", count)

	var city string = "New York" // 声明一个 string 类型变量 city 并初始化为 "New York"
	fmt.Println("初始化变量 - city:", city)

	// 1.3. 声明时省略类型（Go会自动推断类型）
	var price = 99.99 // Go会推断 price 的类型为 float64
	fmt.Println("类型推断 - price:", price)

	// 1.4. 批量声明变量
	var (
		x int
		y string = "Hello"
		z bool
	)
	fmt.Println("批量声明 - x:", x, ", y:", y, ", z:", z)

	// 2. 短变量声明 (:=)
	// 短变量声明只能在函数内部使用，它会自动推断变量类型并进行初始化。
	// 它是声明和初始化变量的简洁方式。

	message := "Hello, Go!" // 声明并初始化一个 string 类型变量 message
	fmt.Println("短变量声明 - message:", message)

	value := 123 // 声明并初始化一个 int 类型变量 value
	fmt.Println("短变量声明 - value:", value)

	// 注意：:= 左侧至少有一个新声明的变量，否则会编译错误。
	// 例如：message := "New Message" 会报错，因为 message 已经声明过。
	// 但如果这样写则可以：message, err := "New Message", nil （err 是新声明的变量）

	// 3. 常量声明 (const)
	// 常量是程序运行时不能修改的固定值。
	// 常量可以是字符、字符串、布尔值或数值。

	const PI float64 = 3.14159 // 声明一个 float64 类型的常量 PI
	fmt.Println("常量 - PI:", PI)

	const GREETING = "你好" // 声明一个字符串常量 GREETING (类型自动推断为 string)
	fmt.Println("常量 - GREETING:", GREETING)

	// 3.1. 批量声明常量
	const (
		StatusOK    int = 200
		StatusError     = 500 // 编译器会自动推断类型为 int
		Name            = "Go"
	)
	fmt.Println("批量常量 - StatusOK:", StatusOK, ", StatusError:", StatusError, ", Name:", Name)

	// 3.2. iota 枚举
	// iota 是一个预声明的标识符，用在常量声明中，表示从0开始的递增整数值。
	const (
		_  = iota             // _ 用于跳过第一个值 0
		KB = 1 << (10 * iota) // 1 << (10 * 1) = 1024
		MB = 1 << (10 * iota) // 1 << (10 * 2) = 1048576
		GB = 1 << (10 * iota) // 1 << (10 * 3)
	)
	fmt.Println("iota 枚举 - KB:", KB, ", MB:", MB, ", GB:", GB)

	// 4. 零值机制 (Zero Value)
	// Go语言中的变量在声明时如果没有显式初始化，会被自动赋予其类型的零值。
	// 这避免了使用未初始化变量导致的运行时错误。

	// 数值类型 (int, float64等) 的零值是 0
	var num int
	var fnum float64
	fmt.Println("零值 - num (int):", num)       // 0
	fmt.Println("零值 - fnum (float64):", fnum) // 0

	// 布尔类型 (bool) 的零值是 false
	var b bool
	fmt.Println("零值 - b (bool):", b) // false

	// 字符串类型 (string) 的零值是空字符串 ""
	var s string
	fmt.Println("零值 - s (string):", s) // ""

	// 指针类型 (*) 的零值是 nil
	var ptr *int
	fmt.Println("零值 - ptr (*int):", ptr) // <nil>

	// 切片 (slice) 的零值是 nil
	var sl []int
	fmt.Println("零值 - sl ([]int):", sl) // [] (输出时可能显示为 []，但其内部为 nil)
	if sl == nil {
		fmt.Println("零值 - sl 是 nil") // true
	}

	// 映射 (map) 的零值是 nil
	var m map[string]int
	fmt.Println("零值 - m (map[string]int):", m) // map[] (输出时可能显示为 map[]，但其内部为 nil)
	if m == nil {
		fmt.Println("零值 - m 是 nil") // true
	}

	// 结构体 (struct) 的零值是其所有字段的零值
	type Person struct {
		Name      string
		Age       int
		IsMarried bool
	}
	var p Person
	fmt.Println("零值 - p (Person struct):", p)     // { 0 false}
	fmt.Println("零值 - p.Name:", p.Name)           // ""
	fmt.Println("零值 - p.Age:", p.Age)             // 0
	fmt.Println("零值 - p.IsMarried:", p.IsMarried) // false

	// 接口 (interface) 的零值是 nil
	var i interface{}
	fmt.Println("零值 - i (interface{}):", i) // <nil>
	if i == nil {
		fmt.Println("零值 - i 是 nil") // true
	}
}
