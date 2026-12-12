// Package deleg 做委托与回调判定。
package deleg

// Deleg 是一份委托。
type Deleg struct {
	Client int
	Path   string
	Recall bool
}

// CanServe 判断客户端能否本地服务。
func CanServe(d Deleg) bool { return !d.Recall }

// RecallList 返回应被收回的路径。
func RecallList(ds []Deleg, writer int) []string {
	var out []string
	for _, d := range ds {
		if d.Client != writer && !d.Recall {
			out = append(out, d.Path)
		}
	}
	return out
}
