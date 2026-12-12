package deleg

import "testing"

func TestDeleg(t *testing.T) {
	ds := []Deleg{{Client: 1, Path: "/a"}, {Client: 2, Path: "/b", Recall: true}, {Client: 3, Path: "/c"}}
	if !CanServe(ds[0]) {
		t.Fatal("未收回应可本地服务")
	}
	if CanServe(ds[1]) {
		t.Fatal("已收回不应本地服务")
	}
	got := RecallList(ds, 1)
	if len(got) != 1 || got[0] != "/c" {
		t.Fatalf("应收回 /c：%v", got)
	}
}
