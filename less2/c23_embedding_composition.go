package main

import "fmt"

// Go语言中没有传统意义上的类继承机制，它通过“组合”(Composition)来实现类似的功能。
// 这种方式被称为“嵌入”(Embedding)，是Go设计哲学“组合优于继承”的核心体现。
// 嵌入允许一个结构体包含另一个结构体类型，从而自动“继承”被嵌入结构体的字段和方法，
// 但本质上仍然是组合关系，而非传统面向对象语言中的继承关系。

// --- 1. 定义基础结构体 ---

// Engine 表示一个引擎，拥有启动和停止功能
type Engine struct {
	Type string
}

func (e Engine) Start() {
	fmt.Printf("%s engine started.\n", e.Type)
}

func (e Engine) Stop() {
	fmt.Printf("%s engine stopped.\n", e.Type)
}

// Wheels 表示车轮，拥有旋转功能
type Wheels struct {
	Count int
}

func (w Wheels) Rotate() {
	fmt.Printf("%d wheels rotating.\n", w.Count)
}

// --- 2. 使用嵌入 (Embedding) 实现组合 ---

// Car 结构体通过嵌入 Engine 和 Wheels 来获得它们的功能
type Car struct {
	// 匿名嵌入 Engine 和 Wheels 结构体
	Engine
	Wheels
	Brand string
}

// Car 也可以有自己的方法
func (c Car) Drive() {
	fmt.Printf("%s car is driving.\n", c.Brand)
	// Car 可以直接调用嵌入结构体的方法，就像是自己的方法一样
	c.Engine.Start() // 也可以直接访问嵌入字段的方法
	c.Rotate()       // 或者简写直接调用
}

// --- 3. 字段冲突与覆盖 (Shadowing) ---
// 如果嵌入的结构体和外部结构体有同名字段，外部结构体字段会“覆盖”嵌入结构体的同名字段。
// 但仍然可以通过完整的路径访问被覆盖的字段。

type Base struct {
	Name string
}

func (b Base) Greet() {
	fmt.Printf("Hello from Base, my name is %s.\n", b.Name)
}

type Derived struct {
	Base
	Name string // 覆盖了 Base 中的 Name 字段
}

func (d Derived) Greet() {
	fmt.Printf("Hello from Derived, my name is %s.\n", d.Name)
}

func exampleC23() {
	fmt.Println("Go语言：Embedding组合代替继承 (\"组合优于继承\")")

	fmt.Println("--- 1. 结构体嵌入示例 ---")
	// 创建 Car 实例
	myCar := Car{
		Engine: Engine{Type: "V6"},
		Wheels: Wheels{Count: 4},
		Brand:  "BMW",
	}

	fmt.Printf("  My car is a %s with a %s engine and %d wheels.\n", myCar.Brand, myCar.Engine.Type, myCar.Wheels.Count)

	// 直接调用嵌入结构体的方法
	myCar.Start()  // 调用 Engine 的 Start 方法
	myCar.Rotate() // 调用 Wheels 的 Rotate 方法

	// 调用 Car 自己的方法，其中又调用了嵌入的方法
	myCar.Drive()
	myCar.Stop() // 调用 Engine 的 Stop 方法

	fmt.Println("\n--- 2. 字段冲突与覆盖示例 ---")
	baseInstance := Base{Name: "BaseName"}
	baseInstance.Greet()

	derivedInstance := Derived{
		Base: Base{Name: "InnerBaseName"},
		Name: "DerivedName", // 外部字段
	}
	fmt.Printf("  Derived instance's outer Name: %s\n", derivedInstance.Name)
	fmt.Printf("  Derived instance's inner Base Name: %s\n", derivedInstance.Base.Name)

	derivedInstance.Greet()      // 调用 Derived 自己的 Greet 方法
	derivedInstance.Base.Greet() // 显式调用嵌入的 Base 的 Greet 方法

	fmt.Println("\n--- 总结 ('组合优于继承'的Go哲学) ---")
	fmt.Println("  - Go通过结构体嵌入实现代码复用，避免了传统继承的复杂性。")
	fmt.Println("  - 嵌入提供了一种隐式的委托机制，外部结构体可以直接访问嵌入类型的方法和字段。")
	fmt.Println("  - 这种组合方式使得设计更加灵活，减少了紧耦合，易于理解和维护。")
	fmt.Println("  - 避免了多重继承的复杂问题，因为每个嵌入都是一个独立的组合单元。")
}
