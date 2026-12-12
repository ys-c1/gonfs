package nfsclient

import "testing"

func TestNfsclient(t *testing.T) {
	r := Req{XID: 1, SentAt: 0, Tries: 1}
	if !Retry(r, 100, 50) {
		t.Fatal("应重传")
	}
	if Retry(r, 10, 50) {
		t.Fatal("未超时不应重传")
	}
	if Retry(Req{SentAt: 0, Tries: 5}, 999, 50) {
		t.Fatal("超次数不应重传")
	}
	if Retry(r, 100, 0) {
		t.Fatal("超时值非法应返回 false")
	}
	rs := []Req{{XID: 1}, {XID: 2}}
	if Outstanding(rs, map[int]bool{1: true}) != 1 {
		t.Fatal("未完成应为 1")
	}
}
