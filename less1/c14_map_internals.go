package main

import (
	"fmt"
)

// Go Map (哈希表) 的底层原理
// Go语言中的 map 是一种无序的键值对集合，底层通过哈希表（hash table）实现。
// 哈希表提供平均 O(1) 的查找、插入和删除操作。

// hmap 结构体（简化版，实际更复杂）
// type hmap struct {
// 	count     int      // 当前存储的元素数量
// 	flags     uint8    // 标志位，表示是否处于写状态、是否正在扩容等
// 	b         uint8    // log_2 of # of buckets (buckets count = 2^b)
// 	hash0     uint32   // hash seed
// 	buckets   unsafe.Pointer // 指向 buckets 数组的指针
// 	oldbuckets unsafe.Pointer // 扩容时指向旧 buckets 数组的指针
// 	nevacuate uintptr  // 扩容进度计数器
// 	extra     *hmapExtra // 存储一些额外信息，比如溢出桶
// }

// bmap 结构体 (bucket，桶)（简化版，实际更复杂）
// 每个 bucket 可以存储固定数量的键值对 (Go 1.14+ 为 8 对)。
// type bmap struct {
// 	topbits  [8]uint8 // 存储哈希值的高8位，用于快速匹配
// 	keys     [8]keytype // 键的数组
// 	elem     [8]valuetype // 值的数组
// 	overflow uintptr  // 指向下一个溢出桶的指针
// }

func exampleC14() {
	fmt.Println("Go语言 Map (哈希表) 底层原理\n")

	// 1. Map 的创建
	// 使用 make 函数创建 map。在创建时，Go会初始化一个 hmap 结构体和初始的 buckets 数组。
	fmt.Println("--- 1. Map 的创建 ---")
	data := make(map[string]int)
	fmt.Printf("  空 map data: %v, len: %d\n", data, len(data))

	// 2. 键的哈希与寻址
	// 当向 map 中插入一个键值对时：
	//   a. 对键进行哈希运算，得到一个哈希值。
	//   b. 根据哈希值和 bucket 数量，计算出键值对应该存储在哪个 bucket 中 ( bucket index = hash % 2^b )。
	//   c. 在目标 bucket 中查找空闲位置存储键值对。如果 bucket 已满，则会使用溢出桶 (overflow bucket)。

	fmt.Println("\n--- 2. 键的哈希与寻址 ---")
	data["apple"] = 1
	data["banana"] = 2
	data["orange"] = 3
	fmt.Printf("  插入元素后 data: %v, len: %d\n", data, len(data))

	// 3. 冲突解决
	// 不同的键可能哈希到同一个 bucket，这就是哈希冲突 (hash collision)。
	// Go Map 使用“链式法”解决冲突：每个 bucket 维护一个指向下一个 bucket 的指针 (overflow)。
	// 当一个 bucket 满了，Go会创建一个新的溢出桶，并将新元素存储在溢出桶中，并将原桶的 overflow 指针指向新桶。
	// 为了演示溢出桶需要大量数据，这里仅作概念性说明。

	// 4. 扩容 (Growing)
	// 当 map 中的元素数量达到一定阈值（由负载因子 loadFactor 决定）时，Go Map 会进行扩容。
	// 负载因子 (loadFactor) = count / (2^b)。当负载因子过高时，表示每个 bucket 存储的元素过多，冲突概率增大，查找效率下降。
	// Go Map 的默认负载因子是 6.5。
	// 扩容过程是渐进式的 (incremental evacuation)：
	//   a. 创建一个新的、更大的 buckets 数组 (通常是原大小的两倍)。
	//   b. 并非一次性将所有旧 buckets 中的数据迁移到新 buckets。
	//   c. 每次 map 操作（如读、写、删除）时，都会检查是否正在扩容，并迁移一到两个旧 buckets 中的数据到新 buckets。
	//   d. 直到所有旧 buckets 的数据都迁移完毕，旧 buckets 数组才会被回收。

	fmt.Println("\n--- 4. 扩容 (概念性说明) ---")
	// 实际扩容过程在运行时由Go自动管理，不易直接观察。
	// 可以通过不断插入元素，观察 map 的容量变化来间接理解。

	// 5. Map 的遍历
	// Map 的遍历是无序的。因为哈希表的底层实现是基于哈希值和桶的，遍历顺序取决于哈希函数、内存布局和扩容过程，所以不能保证顺序。

	fmt.Println("\n--- 5. Map 的遍历 (无序性) ---")
	for k, v := range data {
		fmt.Printf("  键: %s, 值: %d\n", k, v)
	}

	// 每次运行程序，遍历顺序可能不同。
	fmt.Println("  (注意：Map的遍历顺序是随机的，每次运行可能不同)")

	// 6. Map 的删除
	// 使用 delete 函数从 map 中删除键值对。

	fmt.Println("\n--- 6. Map 的删除 ---")
	fmt.Printf("  删除前 data: %v\n", data)
	delete(data, "banana")
	fmt.Printf("  删除 'banana' 后 data: %v\n", data)

	// 7. Map 的并发安全性
	// Go 的 map 不是并发安全的。在并发读写 map 时，可能会导致 panic 或数据不一致。
	// 如果需要在并发环境中使用 map，应该使用 `sync.Map` 或 `sync.RWMutex` 来保护 map 的访问。

	fmt.Println("\n--- 7. Map 的并发安全性 (非并发安全) ---")
	// 示例 (代码仅为说明，不建议直接运行，因为它会 panic)
	// go func() {
	// 	for {
	// 		_ = data["apple"]
	// 	}
	// }()
	//
	// go func() {
	// 	for {
	// 		data["grape"] = 4
	// 	}
	// }()
	// select{}

	fmt.Println("  (在并发读写 map 时，Go运行时会检测到并抛出 panic)\n")

	fmt.Println("总结：")
	fmt.Println("- Go Map 底层是哈希表，平均 O(1) 操作。")
	fmt.Println("- 使用 make 创建，键通过哈希寻址到桶 (bucket)。")
	fmt.Println("- 冲突通过溢出桶解决 (链式法)。")
	fmt.Println("- 扩容是渐进式的，通过负载因子触发。")
	fmt.Println("- Map 遍历无序，非并发安全。并发场景需加锁或使用 sync.Map。")
}
