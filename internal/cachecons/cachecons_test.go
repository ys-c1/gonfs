package cachecons

import "testing"

func TestCachecons(t *testing.T) {
	l := Entry{Key: "k", Version: 1}
	s := Entry{Key: "k", Version: 2}
	if !Stale(l, s) {
		t.Fatal("应判陈旧")
	}
	if Stale(s, l) {
		t.Fatal("不应判陈旧")
	}
	if Stale(Entry{Key: "a", Version: 1}, s) {
		t.Fatal("不同键不应判陈旧")
	}
	if StaleCount([]Entry{l}, []Entry{s}) != 1 {
		t.Fatal("陈旧数应为 1")
	}
}
