package main

import (
	"fmt"
)

// 1. 多返回值 (Multiple Return Values)
// Go函数可以返回多个值，这常用于返回结果和错误信息。
func calculate(a, b int) (int, int) {
	sum := a + b
	diff := a - b
	return sum, diff
}

// 2. 命名返回值 (Named Return Values)
// 可以在函数签名中为返回值命名，这样在函数体内可以直接赋值，并且在return语句中可以省略返回值。
func divide(numerator, denominator int) (result int, err string) {
	if denominator == 0 {
		err = "除数不能为0"
		return // 相当于 return result, err
	}
	result = numerator / denominator
	return // 相当于 return result, err
}

// 3. 可变参数 (Variadic Parameters)
// 函数可以接受不定数量的同类型参数，这些参数在函数体内会作为切片处理。
func sumAll(nums ...int) int {
	total := 0
	for _, num := range nums {
		total += num
	}
	return total
}

// 4. 闭包 (Closures)
// 闭包是一个函数值，它引用了其函数体外部的变量。这些变量在闭包创建时被“捕获”并保留，即使外部函数已经执行完毕。
func makeCounter() func() int {
	count := 0 // 外部变量，被闭包引用
	return func() int {
		count++
		return count
	}
}

// makeAdder 返回一个闭包，该闭包将一个固定的值加到传入的参数上。
func makeAdder(x int) func(int) int {
	return func(y int) int {
		return x + y // x 是外部变量，被闭包捕获
	}
}

func exampleC16() {
	fmt.Println("Go语言函数特性：多返回值、命名返回值、可变参数、闭包\n")

	// --- 1. 多返回值示例 ---
	fmt.Println("--- 1. 多返回值 ---")
	s, d := calculate(10, 5)
	fmt.Printf("  计算结果：和 = %d, 差 = %d\n", s, d)

	// --- 2. 命名返回值示例 ---
	fmt.Println("\n--- 2. 命名返回值 ---")
	res1, err1 := divide(10, 2)
	if err1 != "" {
		fmt.Printf("  除法错误: %s\n", err1)
	} else {
		fmt.Printf("  10 / 2 = %d\n", res1)
	}

	res2, err2 := divide(10, 0)
	if err2 != "" {
		fmt.Printf("  除法错误: %s\n", err2)
	} else {
		fmt.Printf("  10 / 0 = %d\n", res2)
	}

	// --- 3. 可变参数示例 ---
	fmt.Println("\n--- 3. 可变参数 ---")
	fmt.Printf("  sumAll(1, 2, 3) = %d\n", sumAll(1, 2, 3))
	fmt.Printf("  sumAll(10, 20, 30, 40, 50) = %d\n", sumAll(10, 20, 30, 40, 50))

	// 也可以传递切片，但需要使用 ... 展开操作符
	sliceOfNums := []int{100, 200, 300}
	fmt.Printf("  sumAll(sliceOfNums...) = %d\n", sumAll(sliceOfNums...))

	// --- 4. 闭包示例 ---
	fmt.Println("\n--- 4. 闭包 ---")
	// counter1 是一个闭包，它捕获了 makeCounter 函数中的 count 变量。
	counter1 := makeCounter()
	fmt.Printf("  Counter1: %d\n", counter1()) // 1
	fmt.Printf("  Counter1: %d\n", counter1()) // 2

	// counter2 是另一个独立的闭包，有自己的 count 变量。
	counter2 := makeCounter()
	fmt.Printf("  Counter2: %d\n", counter2()) // 1
	fmt.Printf("  Counter1: %d\n", counter1()) // 3 (counter1 的 count 继续增加)

	// makeAdder 闭包示例
	addFive := makeAdder(5)
	addTen := makeAdder(10)
	fmt.Printf("  addFive(3) = %d\n", addFive(3)) // 5 + 3 = 8
	fmt.Printf("  addTen(7) = %d\n", addTen(7))   // 10 + 7 = 17

	// 闭包的常见应用：作为匿名函数，在循环中捕获循环变量。
	// 错误示例：如果不正确使用闭包，可能会导致意想不到的结果
	fmt.Println("\n  闭包与循环变量 (常见陷阱):\n  (不正确的闭包会捕获循环变量的最终值)")
	var funcs []func()
	for i := 0; i < 3; i++ {
		funcs = append(funcs, func() {
			// 这里如果不传入 i，闭包会捕获 i 的最终值 (3)
			fmt.Printf("    不正确捕获的 i: %d\n", i)
		})
	}
	for _, f := range funcs {
		f() // 每次都会打印 3
	}

	// 正确的闭包用法：通过参数传递或创建局部变量来捕获当前循环变量的值
	fmt.Println("\n  闭包与循环变量 (正确用法):")
	funcs = nil // 重置切片
	for i := 0; i < 3; i++ {
		// 方式一：创建局部变量 (推荐)
		j := i
		funcs = append(funcs, func() {
			fmt.Printf("    正确捕获的 i (局部变量): %d\n", j)
		})

		// 方式二：通过函数参数传递 (立即执行的匿名函数)
		// funcs = append(funcs, func(val int) func() {
		// 	return func() {
		// 		fmt.Printf("    正确捕获的 i (函数参数): %d\n", val)
		// 	}
		// }(i))
	}
	for _, f := range funcs {
		f()
	}

	fmt.Println("\n总结：")
	fmt.Println("- 多返回值用于返回结果和错误。")
	fmt.Println("- 命名返回值使代码更清晰，并可省略 return 后的变量。")
	fmt.Println("- 可变参数简化函数签名，将不定数量参数作为切片处理。")
	fmt.Println("- 闭包捕获外部变量，实现数据私有化和状态管理，但需注意循环变量陷阱。")
}
