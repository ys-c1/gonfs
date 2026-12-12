// Package aclcheck 做权限检查顺序。
package aclcheck

// Entry 是一条 ACL。
type Entry struct {
	Allow bool
	User  string
	Mask  bool
}

// Decide 返回是否允许：先命中先决。
func Decide(es []Entry, user string, def bool) bool {
	for _, e := range es {
		if !e.Mask {
			continue
		}
		if e.User == user || e.User == "*" {
			return e.Allow
		}
	}
	return def
}

// MaskedOut 返回被掩码排除的条目数。
func MaskedOut(es []Entry) int {
	n := 0
	for _, e := range es {
		if !e.Mask {
			n++
		}
	}
	return n
}
