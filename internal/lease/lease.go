// Package lease 做租约续期与过期。
package lease

// Lease 是租约。
type Lease struct {
	Client  int
	UntilMs int
}

// Valid 判断租约是否有效。
func Valid(l Lease, now int) bool {
	if l.UntilMs <= 0 {
		return false
	}
	return now < l.UntilMs
}

// Expired 返回已过期的租约数。
func Expired(ls []Lease, now int) int {
	n := 0
	for _, l := range ls {
		if !Valid(l, now) {
			n++
		}
	}
	return n
}
