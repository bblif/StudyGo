package main

import "fmt"

// Go语言中的数组 (Array) vs 切片 (Slice)
// 数组和切片是Go语言中处理同类型数据集合的两种主要方式，但它们在底层实现、长度、行为和使用场景上存在显著差异。

func exampleC15() {
	//func main() {
	fmt.Println("Go语言中的数组 (Array) vs 切片 (Slice)\n")

	// --- 1. 数组 (Arrays) ---
	// - 数组是值类型：当一个数组赋值给另一个数组时，会创建所有元素的副本。
	// - 数组长度固定：数组的长度在声明时就已确定，是其类型的一部分，不能改变。
	// - 声明方式：[长度]类型

	fmt.Println("--- 1. 数组 (Arrays) ---")

	// 1.1. 声明并初始化数组
	var arr1 [5]int // 声明一个长度为5的int类型数组，元素默认为零值
	fmt.Println("  arr1 (零值):", arr1)

	arr2 := [3]string{"red", "green", "blue"} // 声明并初始化一个长度为3的string数组
	fmt.Println("  arr2:", arr2)

	arr3 := [...]int{1, 2, 3, 4, 5} // 编译器自动推断数组长度
	fmt.Println("  arr3 (自动长度):", arr3, ", 长度:", len(arr3))

	// 1.2. 数组是值类型
	fmt.Println("\n  数组作为值类型示例:")
	a := [3]int{1, 2, 3}
	b := a     // b是a的一个完整副本
	b[0] = 100 // 修改b不会影响a
	fmt.Println("    a:", a)
	fmt.Println("    b:", b)

	// --- 2. 切片 (Slices) ---
	// - 切片是对数组的一个抽象，它是一个动态长度的序列。
	// - 切片是引用类型 (更准确地说，切片头是值传递，但它包含一个指向底层数组的指针，因此行为类似引用)。
	// - 切片的底层结构包含三个部分：
	//   1. 指针 (Pointer): 指向底层数组的起始位置。
	//   2. 长度 (Length): 切片中当前元素的数量。
	//   3. 容量 (Capacity): 从切片起始位置到底层数组末尾的元素数量。
	// - 声明方式：[]类型

	fmt.Println("\n--- 2. 切片 (Slices) ---")

	// 2.1. 创建切片
	// 从数组创建切片 (切片是数组的引用)
	fmt.Println("\n  从数组创建切片:")
	arr := [6]int{10, 20, 30, 40, 50, 60}
	s1 := arr[1:4] // 从索引1到索引3 (不包含4)
	fmt.Printf("    arr: %v\n", arr)
	fmt.Printf("    s1: %v, len: %d, cap: %d\n", s1, len(s1), cap(s1)) // s1: [20 30 40], len: 3, cap: 5 (从arr[1]到arr末尾)

	// 使用 make 创建切片
	fmt.Println("\n  使用 make 创建切片:")
	s2 := make([]int, 3, 5)                                            // 类型，长度，容量
	fmt.Printf("    s2: %v, len: %d, cap: %d\n", s2, len(s2), cap(s2)) // s2: [0 0 0], len: 3, cap: 5

	// 直接声明并初始化切片 (Go会隐式创建一个底层数组)
	fmt.Println("\n  直接声明并初始化切片:")
	s3 := []int{1, 2, 3}
	fmt.Printf("    s3: %v, len: %d, cap: %d\n", s3, len(s3), cap(s3)) // s3: [1 2 3], len: 3, cap: 3

	// 2.2. 切片是引用类型 (底层共享数组)
	fmt.Println("\n  切片作为引用类型示例 (底层共享):")
	oldSlice := []int{10, 20, 30}
	newSlice := oldSlice // newSlice 和 oldSlice 指向同一个底层数组
	newSlice[0] = 100    // 修改 newSlice 会影响 oldSlice
	fmt.Println("    oldSlice:", oldSlice)
	fmt.Println("    newSlice:", newSlice)

	// 2.3. 切片的扩容机制 (append)
	// 当切片容量不足时，append 操作会创建一个新的底层数组，并将原切片中的元素复制过去，然后添加新元素。
	// 容量增长策略：
	// - 如果新长度小于或等于原容量的两倍，则新容量为原容量的两倍。
	// - 否则，新容量为新长度。
	// - 但在小容量切片时，可能会有更精细的增长策略，以避免过多的小内存分配。

	fmt.Println("\n  切片的扩容机制 (append):")
	initialSlice := make([]int, 0, 1) // 长度0，容量1
	fmt.Printf("    初始切片: %v, len: %d, cap: %d\n", initialSlice, len(initialSlice), cap(initialSlice))

	initialSlice = append(initialSlice, 1) // 容量足够，不会扩容
	fmt.Printf("    append 1: %v, len: %d, cap: %d\n", initialSlice, len(initialSlice), cap(initialSlice))

	initialSlice = append(initialSlice, 2) // 容量不足 (1 -> 2)，扩容 (1 -> 2)
	fmt.Printf("    append 2: %v, len: %d, cap: %d\n", initialSlice, len(initialSlice), cap(initialSlice))

	initialSlice = append(initialSlice, 3) // 容量不足 (2 -> 4)，扩容 (2 -> 4)
	fmt.Printf("    append 3: %v, len: %d, cap: %d\n", initialSlice, len(initialSlice), cap(initialSlice))

	initialSlice = append(initialSlice, 4, 5, 6, 7, 8) // 容量不足 (4 -> 8)，扩容 (4 -> 8)
	fmt.Printf("    append 4-8: %v, len: %d, cap: %d\n", initialSlice, len(initialSlice), cap(initialSlice))

	// 2.4. `copy` 函数的陷阱与安全复制
	// copy(dst, src) 函数会将 src 切片中的元素复制到 dst 切片中，
	// 复制的数量是 len(dst) 和 len(src) 中的最小值。
	// 注意：copy 只是复制元素，并不会改变 dst 的底层数组指针或容量，
	// 如果 dst 切片的容量不足以容纳 src 的所有元素，则只会复制部分元素。

	fmt.Println("\n  `copy` 函数的陷阱与安全复制:")
	// 陷阱1: dst 容量不足，只复制部分
	dataSrc := []int{1, 2, 3, 4, 5}
	dataDst := make([]int, 3) // 长度3
	copiedCount := copy(dataDst, dataSrc)
	fmt.Printf("    dataSrc: %v\n", dataSrc)
	fmt.Printf("    dataDst: %v, 复制了 %d 个元素\n", dataDst, copiedCount) // dataDst: [1 2 3], 复制了 3 个元素

	// 陷阱2: 浅拷贝 (如果元素是引用类型)
	// 假设我们有一个包含指针的切片 (这里简化为包含结构体)
	type Item struct{ Value int }
	itemsSrc := []*Item{{Value: 1}, {Value: 2}}
	itemsDst := make([]*Item, len(itemsSrc))
	copy(itemsDst, itemsSrc)

	itemsDst[0].Value = 100 // 修改itemsDst[0]指向的Item，itemsSrc[0]也会受影响
	fmt.Println("    itemsSrc (修改后):", itemsSrc[0].Value)
	fmt.Println("    itemsDst (修改后):", itemsDst[0].Value)

	// 安全复制整个切片 (包括底层数组)
	original := []int{10, 20, 30}
	safeCopy := make([]int, len(original))
	copy(safeCopy, original)
	safeCopy[0] = 99 // 修改 safeCopy 不会影响 original
	fmt.Printf("    original: %v\n", original)
	fmt.Printf("    safeCopy: %v\n", safeCopy)

	fmt.Println("\n总结：")
	fmt.Println("- 数组长度固定，是值类型。切片长度可变，是引用类型 (结构体含指针)。")
	fmt.Println("- 切片扩容时可能创建新底层数组，旧引用会失效。")
	fmt.Println("- `copy` 函数只复制元素，不会创建新的底层数组，注意目标切片的长度和容量。")
}
