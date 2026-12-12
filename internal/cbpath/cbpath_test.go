package cbpath

import "testing"

func TestCbpath(t *testing.T) {
	ses := map[int]int{7: 1}
	c := Callback{Client: 1, Session: 7, OK: true}
	if !Valid(c, ses) {
		t.Fatal("应有效")
	}
	if Valid(Callback{Client: 2, Session: 7, OK: true}, ses) {
		t.Fatal("客户端不匹配应无效")
	}
	if Valid(Callback{Client: 1, Session: 9, OK: true}, ses) {
		t.Fatal("会话不存在应无效")
	}
	if Failed([]Callback{c, {Client: 1, Session: 7}}, ses) != 1 {
		t.Fatal("无效数应为 1")
	}
}
