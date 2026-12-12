package replay

import "testing"

func TestReplay(t *testing.T) {
	c := New(1)
	if _, ev := c.Put(Result{XID: 1, Body: "a"}); ev {
		t.Fatal("首条不应淘汰")
	}
	if _, ev := c.Put(Result{XID: 1, Body: "b"}); ev {
		t.Fatal("重复不应淘汰")
	}
	if _, ev := c.Put(Result{XID: 2, Body: "c"}); !ev {
		t.Fatal("满容量应淘汰")
	}
	if _, ok := c.Get(2); !ok {
		t.Fatal("新条应存在")
	}
}
