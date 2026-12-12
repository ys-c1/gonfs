package attrcache

import "testing"

func TestAttrcache(t *testing.T) {
	a := Attr{Inode: 1, Expire: 100}
	if !Fresh(a, 50) {
		t.Fatal("应新鲜")
	}
	if Fresh(a, 100) {
		t.Fatal("到期应陈旧")
	}
	if Refresh([]Attr{a, {Inode: 2, Expire: 10}}, 50) != 1 {
		t.Fatalf("需刷新应为 1")
	}
	if Fresh(Attr{Inode: 3}, 0) {
		t.Fatal("无有效期应陈旧")
	}
}
