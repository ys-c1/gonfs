// Package nfsclient 做客户端重传与超时。
package nfsclient

// Req 是一次请求。
type Req struct {
	XID    int
	SentAt int
	Tries  int
}

// Retry 判断是否应重传。
func Retry(r Req, now, timeout int) bool {
	if timeout <= 0 {
		return false
	}
	return now-r.SentAt >= timeout && r.Tries < 5
}

// Outstanding 返回未完成请求数。
func Outstanding(rs []Req, done map[int]bool) int {
	n := 0
	for _, r := range rs {
		if !done[r.XID] {
			n++
		}
	}
	return n
}
