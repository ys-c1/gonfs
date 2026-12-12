package lease

import "testing"

func TestLease(t *testing.T) {
	l := Lease{Client: 1, UntilMs: 100}
	if !Valid(l, 50) {
		t.Fatal("应有效")
	}
	if Valid(l, 100) {
		t.Fatal("到期应无效")
	}
	if Expired([]Lease{l, {Client: 2, UntilMs: 10}}, 50) != 1 {
		t.Fatal("过期数应为 1")
	}
	if Valid(Lease{Client: 3}, 0) {
		t.Fatal("无有效期应无效")
	}
}
