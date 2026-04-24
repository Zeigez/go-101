# 第5章：切片与映射 📊

## 学习目标
- 掌握切片(slice)的动态特性
- 使用映射(map)作为键值对
- 理解内存管理
- 数据过滤和转换

## 核心概念

### 切片(Slice)
切片的三种特性：指向数组，长度，容量
- `make([]Type, length, capacity)`
- `append()` 动态添加元素

### 映射(Map)
哈希表实现：`make(map[KeyType]ValueType)`
- 键必须可比较（基本类型或不含slice的结构体）
- nil map 可用读取，但写入会panic

### 并发注意
map 不是线程安全的，goroutine 中需要加锁