package openstate

import "testing"

func TestOpenstate(t *testing.T) {
	os := []Open{{ID: 1, Client: 1}, {ID: 2, Client: 1}}
	if Reclaim(os, []int{1}) != 1 {
		t.Fatal("应恢复 1 个")
	}
	dup := append(os, Open{ID: 1, Client: 1})
	if Conflicts(dup) != 1 {
		t.Fatalf("冲突应为 1：%d", Conflicts(dup))
	}
	if Reclaim(nil, nil) != 0 {
		t.Fatal("空集合应为 0")
	}
}
