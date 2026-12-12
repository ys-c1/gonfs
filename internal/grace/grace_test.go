package grace

import "testing"

func TestGrace(t *testing.T) {
	if !InGrace(10, 100) {
		t.Fatal("宽限期内应为真")
	}
	if InGrace(100, 100) {
		t.Fatal("宽限期结束应为假")
	}
	if InGrace(10, 0) {
		t.Fatal("宽限期非法应为假")
	}
	cs := []Client{{ID: 1, Seen: 5}, {ID: 2, Seen: 200}}
	if Reclaimable(cs, 10, 100) != 1 {
		t.Fatalf("可恢复应为 1")
	}
}
