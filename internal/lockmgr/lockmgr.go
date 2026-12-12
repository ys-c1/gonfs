// Package lockmgr 做锁管理与死锁检测。
package lockmgr

// Wait 是等待关系：From 等 To 持有的锁。
type Wait struct {
	From int
	To   int
}

// Deadlock 判断是否存在环。
func Deadlock(ws []Wait) bool {
	next := map[int]int{}
	for _, w := range ws {
		next[w.From] = w.To
	}
	for start := range next {
		seen := map[int]bool{}
		cur := start
		for i := 0; i < len(next)+1; i++ {
			if seen[cur] {
				return true
			}
			seen[cur] = true
			n, ok := next[cur]
			if !ok {
				break
			}
			cur = n
		}
	}
	return false
}
