package quota

import "testing"

func TestQuota(t *testing.T) {
	u := Usage{UsedMB: 90, LimitMB: 100}
	if !Exceeded(u, 20) {
		t.Fatal("应超配额")
	}
	if Exceeded(u, 10) {
		t.Fatal("刚好不超")
	}
	if Utilization(u) != 0.9 {
		t.Fatalf("使用率应为 0.9：%v", Utilization(u))
	}
	if Exceeded(Usage{UsedMB: 1, LimitMB: 0}, 1) {
		t.Fatal("无配额不应判超额")
	}
}
