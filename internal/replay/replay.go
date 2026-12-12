// Package replay 做重放缓存与去重。
package replay

// Result 是一次结果。
type Result struct {
	XID  int
	Body string
}

// Cache 是重放缓存。
type Cache struct {
	items map[int]string
	cap   int
}

// New 建缓存。
func New(cap int) *Cache {
	if cap <= 0 {
		cap = 1
	}
	return &Cache{items: map[int]string{}, cap: cap}
}

// Put 写入，满时返回被淘汰的 XID。
func (c *Cache) Put(r Result) (int, bool) {
	if _, ok := c.items[r.XID]; ok {
		return 0, false
	}
	if len(c.items) >= c.cap {
		for k := range c.items {
			delete(c.items, k)
			c.items[r.XID] = r.Body
			return k, true
		}
	}
	c.items[r.XID] = r.Body
	return 0, false
}

// Get 返回缓存内容。
func (c *Cache) Get(xid int) (string, bool) {
	v, ok := c.items[xid]
	return v, ok
}
