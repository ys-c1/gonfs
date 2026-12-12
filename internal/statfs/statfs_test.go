package statfs

import "testing"

func TestStatfs(t *testing.T) {
	s := Stat{TotalMB: 100, UsedMB: 60, FreeMB: 40}
	if !Consistent(s) {
		t.Fatal("应自洽")
	}
	bad := s
	bad.FreeMB = 30
	if Consistent(bad) {
		t.Fatal("不应自洽")
	}
	if Drift(s, 38) != 2 {
		t.Fatalf("偏差应为 2：%d", Drift(s, 38))
	}
}
