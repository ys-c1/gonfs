// Package grace 做宽限期恢复判定。
package grace

// Client 是一个客户端。
type Client struct {
	ID   int
	Seen int
}

// InGrace 判断是否仍在宽限期内。
func InGrace(now, graceMs int) bool {
	if graceMs <= 0 {
		return false
	}
	return now < graceMs
}

// Reclaimable 返回宽限期内可恢复的客户端数。
func Reclaimable(cs []Client, now, graceMs int) int {
	n := 0
	for _, c := range cs {
		if c.Seen <= now && InGrace(now, graceMs) {
			n++
		}
	}
	return n
}
