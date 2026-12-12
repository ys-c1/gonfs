// Package cbpath 做回调路径与会话绑定。
package cbpath

// Callback 是一次回调。
type Callback struct {
	Client  int
	Session int
	OK      bool
}

// Valid 判断回调是否落在有效会话上。
func Valid(c Callback, sessions map[int]int) bool {
	if !c.OK {
		return false
	}
	owner, ok := sessions[c.Session]
	return ok && owner == c.Client
}

// Failed 返回无效回调数。
func Failed(cs []Callback, sessions map[int]int) int {
	n := 0
	for _, c := range cs {
		if !Valid(c, sessions) {
			n++
		}
	}
	return n
}
