// Package attrcache 做属性缓存与过期。
package attrcache

// Attr 是属性缓存。
type Attr struct {
	Inode  int
	Expire int
}

// Fresh 判断是否新鲜。
func Fresh(a Attr, now int) bool {
	if a.Expire <= 0 {
		return false
	}
	return now < a.Expire
}

// Refresh 返回需要刷新的条数。
func Refresh(as []Attr, now int) int {
	n := 0
	for _, a := range as {
		if !Fresh(a, now) {
			n++
		}
	}
	return n
}
