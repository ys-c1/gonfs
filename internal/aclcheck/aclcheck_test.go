package aclcheck

import "testing"

func TestAclcheck(t *testing.T) {
	es := []Entry{{Allow: true, User: "alice", Mask: true}, {Allow: false, User: "*", Mask: true}, {Allow: true, User: "bob"}}
	if !Decide(es, "alice", false) {
		t.Fatal("alice 应允许")
	}
	if Decide(es, "carol", true) {
		t.Fatal("carol 应拒绝")
	}
	if MaskedOut(es) != 1 {
		t.Fatalf("被掩码应为 1")
	}
	if Decide(es, "dave", false) {
		t.Fatal("未命中应按默认拒绝")
	}
}
