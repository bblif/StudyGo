package main

import "fmt"

// Go语言通过结构体(struct)和方法(method)实现面向对象编程(OOP)的特性。
// Go没有类(Class)的概念，结构体类似于其他语言的类，方法则绑定在结构体上。

// 定义一个Person结构体
type Person struct {
	Name string
	Age  int
}

// --- 值接收者 (Value Receiver) 的方法 ---
// 当方法使用值接收者时，它操作的是接收者的一个副本。
// 对接收者副本的修改不会影响原始结构体实例。
// 适用于：
// 1. 方法不需要修改接收者的数据。
// 2. 接收者是小型结构体或基本类型，复制的开销很小。
// 3. 希望保持原始数据的不可变性。

// Greet 是一个值接收者方法，打印Person的问候语
func (p Person) Greet() {
	fmt.Printf("Hello, my name is %s and I am %d years old.\n", p.Name, p.Age)
}

// HappyBirthdayValue 是一个值接收者方法，尝试增加Person的年龄。
// 注意：此方法修改的是 Person 的副本，不会影响原始 Person 实例的 Age 字段。
func (p Person) HappyBirthdayValue() {
	p.Age++ // 修改的是副本的Age
	fmt.Printf("  (值接收者方法内) Happy Birthday! Now I am %d years old (但原始实例未变)。\n", p.Age)
}

// --- 指针接收者 (Pointer Receiver) 的方法 ---
// 当方法使用指针接收者时，它操作的是接收者所指向的原始结构体实例。
// 对接收者指针指向的数据的修改会影响原始结构体实例。
// 适用于：
// 1. 方法需要修改接收者的数据（如更新字段）。
// 2. 接收者是大型结构体，避免复制可以提高性能。
// 3. 方法需要实现接口，而接口方法通常需要指针接收者以允许修改接收者。

// HappyBirthdayPointer 是一个指针接收者方法，增加Person的年龄。
// 此方法会修改原始 Person 实例的 Age 字段。
func (p *Person) HappyBirthdayPointer() {
	p.Age++ // 修改的是原始实例的Age
	fmt.Printf("  (指针接收者方法内) Happy Birthday! Now I am %d years old (原始实例已更新)。\n", p.Age)
}

// SetName 是一个指针接收者方法，修改Person的姓名。
func (p *Person) SetName(newName string) {
	p.Name = newName
	fmt.Printf("  (指针接收者方法内) My new name is %s.\n", p.Name)
}

func exampleC21() {
	fmt.Println("Go语言：结构体 + 方法实现面向对象（值接收者 vs 指针接收者）\n")

	// 1. 创建Person结构体实例
	fmt.Println("--- 1. 创建结构体实例 ---")
	person1 := Person{Name: "Alice", Age: 30}
	fmt.Printf("  初始 person1: %+v\n", person1)

	// 2. 值接收者方法的使用
	fmt.Println("\n--- 2. 值接收者方法 (操作副本) ---")
	person1.Greet() // 调用值接收者方法

	fmt.Printf("  调用 HappyBirthdayValue 前 person1: %+v\n", person1)
	person1.HappyBirthdayValue()                                           // 调用值接收者方法，尝试修改年龄
	fmt.Printf("  调用 HappyBirthdayValue 后 person1: %+v (年龄未变)\n", person1) // 年龄仍然是30

	// 3. 指针接收者方法的使用
	fmt.Println("\n--- 3. 指针接收者方法 (操作原始实例) ---")
	fmt.Printf("  调用 HappyBirthdayPointer 前 person1: %+v\n", person1)
	person1.HappyBirthdayPointer()                                            // 调用指针接收者方法，修改年龄
	fmt.Printf("  调用 HappyBirthdayPointer 后 person1: %+v (年龄已更新)\n", person1) // 年龄变为31

	fmt.Printf("\n  调用 SetName 前 person1: %+v\n", person1)
	person1.SetName("Alicia")                                    // 调用指针接收者方法，修改姓名
	fmt.Printf("  调用 SetName 后 person1: %+v (姓名已更新)\n", person1) // 姓名变为Alicia

	// 4. 值和指针接收者的使用场景总结
	fmt.Println("\n--- 4. 使用场景总结 ---")
	fmt.Println("  值接收者 (func (p MyType) MethodName())：")
	fmt.Println("    - 当方法不需要修改接收者的数据时使用。")
	fmt.Println("    - 当接收者是小型数据结构时，复制开销可忽略。")
	fmt.Println("    - 保持原始数据的不可变性。")

	fmt.Println("\n  指针接收者 (func (p *MyType) MethodName())：")
	fmt.Println("    - 当方法需要修改接收者的数据时使用。")
	fmt.Println("    - 当接收者是大型数据结构时，避免复制以提高性能。")
	fmt.Println("    - 当方法需要满足某些接口定义时 (例如，需要修改接收者的 io.Writer 接口)。")

	// Go语言的编译器会智能地处理值和指针的转换，即使你有一个值类型的实例，
	// 也可以直接调用它的指针接收者方法，Go会自动取地址。反之亦然。
	// 但为了清晰性和避免意外，通常建议保持一致性。

	fmt.Println("\n总结：")
	fmt.Println("- Go通过结构体和方法实现面向对象。")
	fmt.Println("- 值接收者操作结构体的副本，不修改原始实例。")
	fmt.Println("- 指针接收者操作原始结构体实例，可以修改其数据。")
	fmt.Println("- 选择接收者类型取决于方法是否需要修改接收者以及性能考量。")
}
