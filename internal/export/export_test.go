package export

import "testing"

func TestExport(t *testing.T) {
	e := Export{Path: "/data", Hosts: []string{"10.0.0.1"}}
	if !Allow(e, "10.0.0.1") {
		t.Fatal("应允许")
	}
	if Allow(e, "10.0.0.2") {
		t.Fatal("不在列表应拒绝")
	}
	if Denied(e, []string{"10.0.0.1", "10.0.0.2"}) != 1 {
		t.Fatal("拒绝数应为 1")
	}
	all := Export{Path: "/", Hosts: []string{"*"}}
	if !Allow(all, "any") {
		t.Fatal("通配应允许")
	}
}
