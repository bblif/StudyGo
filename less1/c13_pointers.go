package main

import "fmt"

// Java中的对象引用是隐式的，Go中的指针是显式的。
// 在Java中，当你声明一个对象时，你实际上是声明了一个指向该对象的引用。
// 所有对象都是在堆上分配的，并通过引用传递。
// 在Go中，你可以直接操作值的地址，这提供了更细粒度的控制，但需要更小心。

// updateValueByPointer 接收一个 int 类型的指针作为参数
func updateValueByPointer(ptr *int) {
	*ptr = 200 // 通过指针修改原始值
}

// updatePersonNameByPointer 接收一个 Person 结构体指针作为参数
func updatePersonNameByPointer(p *Person) {
	p.Name = "Jane Doe" // 通过指针修改结构体字段
	// 等价于 (*p).Name = "Jane Doe"
}

type Person struct {
	Name string
	Age  int
}

// 为了演示，我们将此文件的 `main` 函数重命名为 `exampleC13`。
// 如果要运行此文件，请将 `exampleC13` 改回 `main` 或从其他 `main` 函数调用 `exampleC13()`。
func exampleC13() {
	fmt.Println("Go语言中的显式指针使用 (对比Java的隐式引用)\n")

	// 1. 什么是内存地址和指针？
	// - 内存地址：每个变量都存储在计算机内存中的一个特定位置，这个位置有一个唯一的编号，称为内存地址。
	// - 指针：一个存储了另一个变量内存地址的变量。它“指向”内存中的那个变量。

	fmt.Println("--- 1. 内存地址和指针 ---")
	var num int = 10
	fmt.Println("  变量 num 的值:", num)            // 输出 num 的值
	fmt.Println("  变量 num 的内存地址 (&num):", &num) // 使用 & 运算符获取 num 的内存地址

	var ptr *int                               // 声明一个 int 类型的指针变量 ptr
	ptr = &num                                 // 将 num 的地址赋值给 ptr
	fmt.Println("  指针 ptr 的值 (存储的地址):", ptr)   // 输出 ptr 存储的地址 (与 &num 相同)
	fmt.Println("  指针 ptr 指向的值 (*ptr):", *ptr) // 使用 * 运算符（解引用）获取 ptr 指向的值

	// 2. & 运算符 (取地址运算符)
	// - `&` 运算符用于获取一个变量的内存地址。
	// - 结果是一个指针类型，例如 `&num` 的类型是 `*int`。

	fmt.Println("\n--- 2. & 运算符 (取地址运算符) ---")
	value := 42
	p := &value // p 现在存储了 value 的内存地址
	fmt.Println("  value 的值:", value)
	fmt.Println("  value 的地址 (p):", p)

	// 3. * 运算符 (解引用运算符 / 值运算符)
	// - `*` 运算符用于访问指针指向的内存地址处存储的值。
	// - 也可以用于声明指针类型，例如 `var ptr *int` 表示 ptr 是一个指向 int 类型的指针。

	fmt.Println("\n--- 3. * 运算符 (解引用运算符) ---")
	fmt.Println("  通过指针 p 访问 value 的值 (*p):", *p) // 输出 42

	*p = 100                                    // 通过指针修改 value 的值
	fmt.Println("  通过 *p 修改后 value 的值:", value) // 输出 100

	// 4. 指针作为函数参数 (Go中的"引用传递"效果)
	// Go语言总是按值传递。当传递一个指针作为参数时，传递的是指针本身的副本。
	// 但这个指针副本仍然指向内存中的同一个原始数据，因此可以通过指针修改原始数据。

	fmt.Println("\n--- 4. 指针作为函数参数 ---")
	number := 100
	fmt.Println("  调用 updateValueByPointer 前 number:", number) // 输出 100
	updateValueByPointer(&number)                              // 传递 number 变量的地址
	fmt.Println("  调用 updateValueByPointer 后 number:", number) // 输出 200 (原始值被修改)

	// 结构体指针作为函数参数
	person := Person{Name: "John Doe", Age: 30}
	fmt.Println("  调用 updatePersonNameByPointer 前 Person:", person)
	updatePersonNameByPointer(&person)                              // 传递结构体 person 的地址
	fmt.Println("  调用 updatePersonNameByPointer 后 Person:", person) // Name 字段被修改

	// 5. 对比Java的隐式引用
	// Java: 对象变量存储的是对象的引用（地址），对对象的修改是直接修改原始对象。
	// Go: 你必须显式地使用 `&` 获取地址，并使用 `*` 解引用来操作原始值。
	// Go的这种显式性使得代码更清晰地表明正在操作的是原值还是副本。

	fmt.Println("\n--- 5. 对比Java的隐式引用 ---")

	// Java 示例 (概念性)
	// class MyObject { int value; }
	// MyObject obj1 = new MyObject();
	// obj1.value = 10;
	// MyObject obj2 = obj1; // obj2 和 obj1 引用同一个对象
	// obj2.value = 20; // 修改 obj2 会影响 obj1
	// System.out.println(obj1.value); // 输出 20

	// Go 显式指针实现了类似Java引用的效果，但需要明确声明和操作。
	goValue := 10
	goPtr := &goValue                                    // goPtr 存储 goValue 的地址
	goPtrCopy := goPtr                                   // goPtrCopy 是 goPtr 的副本，但它们都指向同一个 goValue 的地址
	*goPtrCopy = 20                                      // 通过 goPtrCopy 修改 goValue
	fmt.Println("  Go 模拟 Java 引用效果 - goValue:", goValue) // 输出 20

	// 6. 指针的零值
	// 指针的零值是 nil (空指针)。
	fmt.Println("\n--- 6. 指针的零值 ---")
	var nullPtr *int
	fmt.Println("  空指针 nullPtr 的值:", nullPtr) // 输出 <nil>

	// 尝试解引用一个 nil 指针会导致运行时 panic。
	// if nullPtr != nil {
	// 	fmt.Println("解引用空指针:", *nullPtr)
	// }

	fmt.Println("\n总结：")
	fmt.Println("- `&` 运算符获取变量的内存地址。")
	fmt.Println("- `*` 运算符用于声明指针类型和解引用指针获取值。")
	fmt.Println("- Go语言总是按值传递，但传递指针的副本可以实现修改原始值的效果。")
	fmt.Println("- 与Java的隐式引用不同，Go的指针操作是显式的，需要程序员明确管理。")
}
