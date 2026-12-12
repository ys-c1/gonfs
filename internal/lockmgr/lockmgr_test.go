package lockmgr

import "testing"

func TestLockmgr(t *testing.T) {
	if !Deadlock([]Wait{{From: 1, To: 2}, {From: 2, To: 1}}) {
		t.Fatal("应判死锁")
	}
	if Deadlock([]Wait{{From: 1, To: 2}, {From: 2, To: 3}}) {
		t.Fatal("链状不应判死锁")
	}
	if Deadlock(nil) {
		t.Fatal("空集合不应判死锁")
	}
}
