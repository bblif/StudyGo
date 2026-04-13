package main

import (
	"fmt"
	"log"
	// 引入一个第三方包作为go mod get的示例，例如 go-spew
	// 实际项目中，你需要先运行 go get github.com/davecgh/go-spew/spew
	// "github.com/davecgh/go-spew/spew"
)

// 导出规则示例
// PublicVariable 是一个导出的变量，因为它以大写字母开头。
var PublicVariable = "这是一个导出的公共变量"

// privateVariable 是一个未导出的变量，因为它以小写字母开头。
var privateVariable = "这是一个未导出的私有变量"

// PublicFunction 是一个导出的公共函数。
func PublicFunction() {
	fmt.Println("这是 PublicFunction，一个导出的公共函数。")
}

// privateFunction 是一个未导出的私有函数。
func privateFunction() {
	fmt.Println("这是 privateFunction，一个未导出的私有函数。")
}

// PublicStruct 是一个导出的公共结构体。
type PublicStruct struct {
	ExportedField   string // 导出的字段
	unexportedField string // 未导出的字段
}

// privateStruct 是一个未导出的私有结构体。
type privateStruct struct {
	Field string
}

func exampleC17() {
	fmt.Println("Go语言包管理机制：Go Modules 与导出规则\n")

	// --- 1. Go Modules 简介 ---
	// Go Modules 是 Go 语言官方的包管理系统，自 Go 1.11 引入并成为 Go 1.14 默认。
	// 它用于管理项目的依赖关系，允许在项目目录之外存储依赖项，并支持版本控制。
	// 每个模块由一个 go.mod 文件定义，该文件跟踪模块的路径、版本和依赖项。

	fmt.Println("--- 1. Go Modules 简介 ---")
	fmt.Println("  Go Modules 是 Go 语言的官方包管理系统，通过 go.mod 文件管理依赖。\n")

	// --- 2. go mod init ---
	// go mod init 命令用于在当前目录初始化一个新的模块。
	// 它会创建一个 go.mod 文件，该文件定义了模块的路径，并初始化了模块的依赖。
	// 示例 (命令行操作):
	//   cd myproject
	//   go mod init example.com/myproject
	// 这会在 myproject 目录下创建一个 go.mod 文件。

	fmt.Println("--- 2. go mod init (命令行操作) ---")
	fmt.Println("  `go mod init <module-path>`: 初始化一个新模块，生成 go.mod 文件。\n")

	// --- 3. go mod get ---
	// go mod get 命令用于添加、升级或降级模块依赖。
	// 它会下载指定的模块及其依赖，并更新 go.mod 和 go.sum 文件。
	// 示例 (命令行操作):
	//   go get github.com/davecgh/go-spew/spew  (下载最新版本)
	//   go get github.com/davecgh/go-spew/spew@v1.1.3 (下载指定版本)

	fmt.Println("--- 3. go mod get (命令行操作) ---")
	fmt.Println("  `go get <module-path>[@version]`: 添加或更新模块依赖，更新 go.mod 和 go.sum。\n")

	// 模拟使用第三方包 (需要先 go get)
	// spew.Dump(map[string]interface{}{"key": 1, "value": []int{1, 2, 3}})

	// --- 4. go mod tidy ---
	// go mod tidy 命令用于清理和同步模块的依赖关系。
	// 它会移除 go.mod 中不再需要的依赖项，并添加代码中实际使用但 go.mod 中未列出的依赖项。
	// 示例 (命令行操作):
	//   go mod tidy
	// 这是一个非常常用的命令，用于保持 go.mod 文件的准确性。

	fmt.Println("--- 4. go mod tidy (命令行操作) ---")
	fmt.Println("  `go mod tidy`: 清理和同步 go.mod 文件，移除无用依赖，添加缺失依赖。\n")

	// --- 5. 导出规则 (可见性) ---
	// 在 Go 语言中，标识符 (变量、函数、结构体、接口、方法等) 的可见性由其名称的首字母大小写决定。
	// - 大写字母开头：导出的 (Exported)，可以在包外部访问。
	// - 小写字母开头：未导出的 (Unexported)，只能在包内部访问。

	fmt.Println("--- 5. 导出规则 (可见性) ---")

	// 5.1. 变量导出示例
	fmt.Println("  变量导出示例:")
	fmt.Println("    公共变量 PublicVariable:", PublicVariable)
	// fmt.Println("    私有变量 privateVariable:", privateVariable) // 在包外无法直接访问

	// 5.2. 函数导出示例
	fmt.Println("\n  函数导出示例:")
	PublicFunction()
	// privateFunction() // 在包外无法直接调用

	// 5.3. 结构体和字段导出示例
	fmt.Println("\n  结构体和字段导出示例:")
	myStruct := PublicStruct{
		ExportedField:   "我可以被访问",
		unexportedField: "我不能被直接访问", // 可以在包内初始化
	}
	fmt.Println("    公共结构体 PublicStruct:", myStruct)
	fmt.Println("    公共字段 ExportedField:", myStruct.ExportedField)
	// fmt.Println("    私有字段 unexportedField:", myStruct.unexportedField) // 在包外无法直接访问

	// 尝试创建一个私有结构体 (在当前包内可以)
	_ = privateStruct{Field: "私有结构体"}
	// var ps privateStruct // 在包内可以声明
	// fmt.Println(ps)

	fmt.Println("\n总结：")
	fmt.Println("- Go Modules 是 Go 的官方包管理工具，通过 go.mod 管理依赖。")
	fmt.Println("- `go mod init` 初始化模块，`go get` 管理依赖，`go mod tidy` 清理依赖。")
	fmt.Println("- 标识符首字母大写表示导出（公共），小写表示未导出（私有）。")

	// 注意：log 包在这里没有被实际使用，但为了演示目的，有时可能会保留一些导入。
	// 在实际项目中，建议移除未使用的导入，避免编译警告。
	// 我们可以通过 go mod tidy 来处理未使用的导入，但这里是作为说明文件，所以暂时保留。
	_ = log.Printf // 避免 log 包未使用导致的编译错误，仅用于演示
}
