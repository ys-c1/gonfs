package writeback

import "testing"

func TestWriteback(t *testing.T) {
	ps := []Page{{ID: 1, Dirty: true, AgeMs: 100}, {ID: 2, Dirty: true, AgeMs: 10}, {ID: 3}}
	if Due(ps, 50) != 1 {
		t.Fatalf("应回写 1 页：%d", Due(ps, 50))
	}
	if Batch(ps, 5) != 2 {
		t.Fatalf("批大小应为 2：%d", Batch(ps, 5))
	}
	if Batch(ps, 1) != 1 {
		t.Fatal("应受上限约束")
	}
	if Batch(ps, 0) != 0 {
		t.Fatal("上限非法应为 0")
	}
}
