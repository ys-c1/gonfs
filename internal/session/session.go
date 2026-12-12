// Package session 做会话槽位与容量。
package session

// Table 是会话表。
type Table struct {
	Cap   int
	Slots map[int]bool
}

// Use 占用一个槽位。
func (t *Table) Use(id int) bool {
	if t.Cap <= 0 || len(t.Slots) >= t.Cap {
		return false
	}
	if t.Slots[id] {
		return false
	}
	t.Slots[id] = true
	return true
}

// Free 释放槽位。
func (t *Table) Free(id int) {
	delete(t.Slots, id)
}

// Usage 返回占用率。
func (t *Table) Usage() float64 {
	if t.Cap <= 0 {
		return 0
	}
	return float64(len(t.Slots)) / float64(t.Cap)
}
