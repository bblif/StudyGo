package main

import "fmt"

func modifyValue(x int) {
	x = 20 // 修改的是副本
}

func modifyArray(arr [3]int) {
	arr[0] = 99 // 修改的是副本
}

func modifySlice(s []int) {
	s[0] = 99           // 修改的是底层数组
	s = append(s, 4, 5) // 修改的是切片本身，不会影响原切片（因为容量已满，会创建新的底层数组）
	fmt.Println("在 modifySlice 内部 (修改后):", s, "地址:", &s[0])
}

func modifyMap(m map[string]int) {
	m["c"] = 30 // 修改的是 map 引用的实际数据
	delete(m, "a")
}

func exampleC12() {
	// 注意：在同一个包中不能有多个 `main` 函数。
	// 为了演示，我们将此文件的 `main` 函数重命名为 `exampleC12`。
	// 如果要运行此文件，请将 `exampleC12` 改回 `main` 或从其他 `main` 函数调用 `exampleC12()`。
	fmt.Println("Go语言中的值类型与引用类型\n")

	// 1. 值类型 (Value Types)
	// - Go语言中的值类型包括：整型 (int, int8, ...)、浮点型 (float32, float64)、布尔型 (bool)、字符串 (string)、数组 (array) 和结构体 (struct)。
	// - 当你将一个值类型变量赋值给另一个变量时，会创建一个原始值的副本。
	// - 对副本的修改不会影响原始值。

	fmt.Println("--- 值类型示例 ---")

	// 1.1. 整型 (int)
	num1 := 10
	num2 := num1 // num2 是 num1 的副本
	num2 = 20    // 修改 num2 不会影响 num1
	fmt.Println("整型：")
	fmt.Println("  num1 (原始值):", num1) // 输出 10
	fmt.Println("  num2 (副本):", num2)  // 输出 20

	// 1.2. 数组 (array)
	// 数组的长度是其类型的一部分，[3]int 和 [4]int 是不同的类型。
	arr1 := [3]int{1, 2, 3}
	arr2 := arr1  // arr2 是 arr1 的副本
	arr2[0] = 100 // 修改 arr2 不会影响 arr1
	fmt.Println("\n数组：")
	fmt.Println("  arr1 (原始值):", arr1) // 输出 [1 2 3]
	fmt.Println("  arr2 (副本):", arr2)  // 输出 [100 2 3]

	// 1.3. 结构体 (struct)
	type Point struct {
		X, Y int
	}

	p1 := Point{X: 1, Y: 2}
	p2 := p1  // p2 是 p1 的副本
	p2.X = 10 // 修改 p2 不会影响 p1
	fmt.Println("\n结构体：")
	fmt.Println("  p1 (原始值):", p1) // 输出 {1 2}
	fmt.Println("  p2 (副本):", p2)  // 输出 {10 2}

	// 1.4. 值类型作为函数参数
	// 当值类型作为函数参数传递时，函数接收的是该值的一个副本。
	fmt.Println("\n值类型作为函数参数：")
	a := 10
	fmt.Println("  调用 modifyValue 前 a:", a) // 输出 10
	modifyValue(a)
	fmt.Println("  调用 modifyValue 后 a:", a) // 输出 10 (a 的值未改变)

	arrayParam := [3]int{10, 20, 30}
	fmt.Println("  调用 modifyArray 前 arrayParam:", arrayParam)
	modifyArray(arrayParam)
	fmt.Println("  调用 modifyArray 后 arrayParam:", arrayParam) // (arrayParam 的值未改变)

	// 2. 引用类型 (Reference Types)
	// - Go语言中的引用类型包括：切片 (slice)、映射 (map) 和通道 (channel)。
	// - 引用类型变量存储的是底层数据结构的内存地址（或指向底层数据结构的指针）。
	// - 当你将一个引用类型变量赋值给另一个变量时，它们都指向同一个底层数据结构。
	// - 对其中一个变量的修改会影响所有指向该底层数据结构的变量。
	// - 虽然通常被称为“引用类型”，但从技术上讲，它们在Go中是通过值传递的。只是这些“值”本身是包含指向底层数据结构的指针的结构体。

	fmt.Println("\n--- 引用类型示例 ---")

	// 2.1. 切片 (slice)
	// 切片是对底层数组的一个“视图”。它包含指向底层数组的指针、长度和容量。
	slice1 := []int{1, 2, 3}
	slice2 := slice1 // slice2 和 slice1 指向同一个底层数组
	slice2[0] = 100  // 修改 slice2 会影响 slice1
	fmt.Println("切片：")
	fmt.Println("  slice1 (原始值):", slice1)   // 输出 [100 2 3]
	fmt.Println("  slice2 (副本/引用):", slice2) // 输出 [100 2 3]

	// 切片作为函数参数
	fmt.Println("\n切片作为函数参数：")
	sliceParam := []int{1, 2, 3}
	fmt.Println("  调用 modifySlice 前 sliceParam:", sliceParam, "地址:", &sliceParam[0])
	modifySlice(sliceParam)
	fmt.Println("  调用 modifySlice 后 sliceParam:", sliceParam) // sliceParam[0] 被修改为 99
	// 注意：如果函数内部对切片进行了 append 且导致扩容，那么原切片不会受到影响。
	// 因为 append 可能会创建新的底层数组，并返回一个新的切片头。

	// 2.2. 映射 (map)
	// map 是一种无序的键值对集合。map 变量存储的是指向底层哈希表的指针。
	map1 := map[string]int{"a": 1, "b": 2}
	map2 := map1    // map2 和 map1 指向同一个底层哈希表
	map2["a"] = 100 // 修改 map2 会影响 map1
	fmt.Println("\n映射：")
	fmt.Println("  map1 (原始值):", map1)   // 输出 map[a:100 b:2]
	fmt.Println("  map2 (副本/引用):", map2) // 输出 map[a:100 b:2]

	// map 作为函数参数
	fmt.Println("\n映射作为函数参数：")
	mapParam := map[string]int{"a": 10, "b": 20}
	fmt.Println("  调用 modifyMap 前 mapParam:", mapParam)
	modifyMap(mapParam)
	fmt.Println("  调用 modifyMap 后 mapParam:", mapParam) // mapParam 被修改

	// 2.3. 通道 (channel)
	// channel 用于在 Go 协程之间进行通信。channel 变量存储的是指向底层 channel 结构体的指针。
	// channel 只能通过 make 函数创建。
	fmt.Println("\n通道 (Channel):")
	ch1 := make(chan int, 1) // 创建一个容量为1的 int 类型通道
	ch2 := ch1               // ch2 和 ch1 指向同一个通道

	ch1 <- 10    // 通过 ch1 发送数据
	val := <-ch2 // 通过 ch2 接收数据
	fmt.Println("  通过 ch1 发送，通过 ch2 接收到的值:", val)

	// 关闭通道
	close(ch1)

	// 注意：通道的发送和接收操作会直接影响通道的状态，因为它们指向的是同一个底层通道。

	fmt.Println("\n总结：")
	fmt.Println("- 值类型：赋值时创建副本，修改副本不影响原始值。")
	fmt.Println("- 引用类型 (slice, map, channel)：赋值时共享底层数据结构，修改会影响所有引用。")
	fmt.Println("- 虽然在Go中所有参数都是按值传递的，但对于引用类型，传递的值是其内部指针的副本，因此它们仍然能修改同一份底层数据。")
}
