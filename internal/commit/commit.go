// Package commit 做提交与稳定存储确认。
package commit

// Write 是一次写。
type Write struct {
	ID       int
	Stable   bool
	Verified bool
}

// Durable 判断是否已落稳。
func Durable(w Write) bool { return w.Stable && w.Verified }

// Unsafe 返回未落稳的写数。
func Unsafe(ws []Write) int {
	n := 0
	for _, w := range ws {
		if !Durable(w) {
			n++
		}
	}
	return n
}
