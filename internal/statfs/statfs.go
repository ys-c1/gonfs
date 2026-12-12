// Package statfs 做容量统计与一致性核对。
package statfs

// Stat 是容量统计。
type Stat struct {
	TotalMB int
	UsedMB  int
	FreeMB  int
}

// Consistent 判断三项是否自洽。
func Consistent(s Stat) bool {
	return s.UsedMB+s.FreeMB == s.TotalMB
}

// Drift 返回与实际空闲的偏差。
func Drift(s Stat, actualFree int) int {
	d := s.FreeMB - actualFree
	if d < 0 {
		return -d
	}
	return d
}
