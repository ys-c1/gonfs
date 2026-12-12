package session

import "testing"

func TestSession(t *testing.T) {
	tb := &Table{Cap: 2, Slots: map[int]bool{}}
	if !tb.Use(1) || !tb.Use(2) {
		t.Fatal("前两个应成功")
	}
	if tb.Use(3) {
		t.Fatal("满容量应拒绝")
	}
	if tb.Use(1) {
		t.Fatal("重复占用应拒绝")
	}
	tb.Free(1)
	if tb.Usage() != 0.5 {
		t.Fatalf("占用率应为 0.5：%v", tb.Usage())
	}
	if (&Table{Cap: 0, Slots: map[int]bool{}}).Use(1) {
		t.Fatal("零容量应拒绝")
	}
}
