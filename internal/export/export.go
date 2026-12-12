// Package export 做导出点与主机访问控制。
package export

// Export 是一个导出点。
type Export struct {
	Path     string
	Hosts    []string
	ReadOnly bool
}

// Allow 判断主机能否访问。
func Allow(e Export, host string) bool {
	for _, h := range e.Hosts {
		if h == host || h == "*" {
			return true
		}
	}
	return false
}

// Denied 返回被拒绝的主机数。
func Denied(e Export, hosts []string) int {
	n := 0
	for _, h := range hosts {
		if !Allow(e, h) {
			n++
		}
	}
	return n
}
