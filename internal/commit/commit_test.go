package commit

import "testing"

func TestCommit(t *testing.T) {
	if !Durable(Write{ID: 1, Stable: true, Verified: true}) {
		t.Fatal("应判落稳")
	}
	if Durable(Write{ID: 2, Stable: true}) {
		t.Fatal("未校验不应判落稳")
	}
	ws := []Write{{ID: 1, Stable: true, Verified: true}, {ID: 2}}
	if Unsafe(ws) != 1 {
		t.Fatalf("未落稳应为 1：%d", Unsafe(ws))
	}
}
