// Package writeback 做延迟写回与批量提交。
package writeback

// Page 是一个脏页。
type Page struct {
	ID    int
	Dirty bool
	AgeMs int
}

// Due 返回应回写的页数。
func Due(ps []Page, ageMs int) int {
	n := 0
	for _, p := range ps {
		if p.Dirty && p.AgeMs >= ageMs {
			n++
		}
	}
	return n
}

// Batch 返回本批大小。
func Batch(ps []Page, max int) int {
	if max <= 0 {
		return 0
	}
	n := 0
	for _, p := range ps {
		if p.Dirty {
			n++
		}
	}
	if n > max {
		return max
	}
	return n
}
