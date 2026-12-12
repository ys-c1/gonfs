// Package quota 做配额与拒绝判定。
package quota

// Usage 是用量。
type Usage struct {
	UsedMB  int
	LimitMB int
}

// Exceeded 判断是否超额。
func Exceeded(u Usage, add int) bool {
	if u.LimitMB <= 0 || add < 0 {
		return false
	}
	return u.UsedMB+add > u.LimitMB
}

// Utilization 返回使用率。
func Utilization(u Usage) float64 {
	if u.LimitMB <= 0 {
		return 0
	}
	return float64(u.UsedMB) / float64(u.LimitMB)
}
