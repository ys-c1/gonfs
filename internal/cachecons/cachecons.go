// Package cachecons 做缓存一致性校验。
package cachecons

// Entry 是缓存项。
type Entry struct {
	Key     string
	Version int
	Server  int
}

// Stale 判断缓存是否陈旧：本地版本落后于服务端。
func Stale(local, server Entry) bool {
	return local.Key == server.Key && local.Version < server.Version
}

// StaleCount 返回陈旧项数。
func StaleCount(locals, servers []Entry) int {
	byKey := map[string]Entry{}
	for _, s := range servers {
		byKey[s.Key] = s
	}
	n := 0
	for _, l := range locals {
		if s, ok := byKey[l.Key]; ok && Stale(l, s) {
			n++
		}
	}
	return n
}
