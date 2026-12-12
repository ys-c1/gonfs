// Package openstate 做打开状态与重启恢复。
package openstate

// Open 是一次打开。
type Open struct {
	ID     int
	Client int
	Mode   int
}

// Reclaim 返回应被恢复的打开数。
func Reclaim(os []Open, known []int) int {
	set := map[int]bool{}
	for _, id := range known {
		set[id] = true
	}
	n := 0
	for _, o := range os {
		if !set[o.ID] {
			n++
		}
	}
	return n
}

// Conflicts 返回同一客户端重复打开同一文件的对数。
func Conflicts(os []Open) int {
	seen := map[int]int{}
	n := 0
	for _, o := range os {
		if c, ok := seen[o.ID]; ok && c == o.Client {
			n++
			continue
		}
		seen[o.ID] = o.Client
	}
	return n
}
