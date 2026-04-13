package main

import "fmt"

// Go语言中的接口(Interface)是其最核心的设计之一，它通过“隐式实现”和“鸭子类型”(Duck Typing)的哲学，
// 实现了高度的灵活性和解耦。Go语言的接口定义了一组方法签名，任何类型只要实现了接口中所有的方法，
// 就被认为实现了该接口，无需显式声明。

// --- 什么是鸭子类型 (Duck Typing)? ---
// “当看到一只鸟走起来像鸭子、游泳起来像鸭子、叫起来也像鸭子，那么这只鸟就可以被称为鸭子。”
// 在Go中，这意味着一个类型只要“看起来像”一个接口（即拥有接口定义的所有方法），它就是这个接口的实现，
// 而不需要显式地声明它实现了这个接口。

// --- 定义一个接口 ---
// 定义一个 Greeter 接口，它有一个方法：SayHello()
type Greeter interface {
	SayHello()
}

// --- 定义实现 Greeter 接口的类型 ---

// 定义一个 InterfacePerson 结构体
type InterfacePerson struct {
	Name string
}

// InterfacePerson 类型实现了 Greeter 接口的 SayHello 方法
func (p InterfacePerson) SayHello() {
	fmt.Printf("Hello, my name is %s.\n", p.Name)
}

// Dog 类型
type InterfaceDog struct {
	Name string
}

// InterfaceDog 类型实现了 Greeter 接口的 SayHello 方法
func (d InterfaceDog) SayHello() {
	fmt.Printf("Woof! My name is %s.\n", d.Name)
}

// Robot 类型 (可能没有 SayHello 方法)
type Robot struct {
	Model string
}

// Robot 类型并没有实现 Greeter 接口的 SayHello 方法

// --- 使用接口作为函数参数 ---
// GreetInEnglish 函数接受一个 Greeter 接口类型的参数。
// 任何实现了 Greeter 接口的类型都可以作为参数传入此函数。
func GreetInEnglish(g Greeter) {
	g.SayHello() // 调用接口方法
}

func exampleC22() {
	fmt.Println("Go语言接口的隐式实现 (Duck Typing) ")

	// 1. 创建具体类型的实例
	fmt.Println("--- 1. 创建具体类型的实例 ---")
	person := InterfacePerson{Name: "Alice"}
	dog := InterfaceDog{Name: "Buddy"}
	robot := Robot{Model: "T-800"}

	fmt.Printf("  person 是 Person 类型: %+v\n", person)
	fmt.Printf("  dog 是 Dog 类型: %+v\n", dog)
	fmt.Printf("  robot 是 Robot 类型: %+v\n", robot)

	// 2. 将具体类型赋值给接口类型
	fmt.Println("\n--- 2. 将具体类型赋值给接口类型 ---")
	var greeter1 Greeter
	greeter1 = person // Person 隐式实现了 Greeter 接口
	fmt.Printf("  greeter1 (由 Person 赋值): %T, 值: %+v\n", greeter1, greeter1)

	var greeter2 Greeter
	greeter2 = dog // Dog 隐式实现了 Greeter 接口
	fmt.Printf("  greeter2 (由 Dog 赋值): %T, 值: %+v\n", greeter2, greeter2)

	// var greeter3 Greeter
	// greeter3 = robot // 编译错误：Robot 没有实现 Greeter 接口 (缺少 SayHello 方法)
	// fmt.Printf("  greeter3 (由 Robot 赋值): %T, 值: %+v\n", greeter3, greeter3)

	// 3. 通过接口调用方法 (多态性)
	fmt.Println("\n--- 3. 通过接口调用方法 (多态性) ---")
	fmt.Print("  通过 greeter1 调用 SayHello: ")
	greeter1.SayHello()

	fmt.Print("  通过 greeter2 调用 SayHello: ")
	greeter2.SayHello()

	// 4. 接口作为函数参数
	fmt.Println("\n--- 4. 接口作为函数参数 ---")
	fmt.Print("  使用 Person 调用 GreetInEnglish: ")
	GreetInEnglish(person)

	fmt.Print("  使用 Dog 调用 GreetInEnglish: ")
	GreetInEnglish(dog)

	// 尝试使用 Robot 调用 GreetInEnglish 会导致编译错误，因为它没有实现 Greeter 接口
	// GreetInEnglish(robot) // 编译错误

	// 5. 空接口 (interface{}) - 可以表示任何类型
	fmt.Println("\n--- 5. 空接口 (interface{}) ---")
	var anything interface{}
	anything = 100
	fmt.Printf("  anything (int): %T, 值: %+v\n", anything, anything)
	anything = "hello Go"
	fmt.Printf("  anything (string): %T, 值: %+v\n", anything, anything)
	anything = person
	fmt.Printf("  anything (InterfacePerson): %T, 值: %+v\n", anything, anything)

	fmt.Println("\n总结：")
	fmt.Println("- Go接口定义了一组方法签名。")
	fmt.Println("- 任何类型，只要实现了接口中的所有方法，就隐式实现了该接口。")
	fmt.Println("- 这种隐式实现是Go鸭子类型哲学的体现。")
	fmt.Println("- 接口实现了多态性，允许代码与抽象而非具体类型交互。")
	fmt.Println("- 空接口 `interface{}` (或 `any`) 可以持有任何类型的值。")
}
