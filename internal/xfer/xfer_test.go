package xfer

import "testing"

func TestXfer(t *testing.T) {
	if Chunks(1000, 512) != 2 {
		t.Fatalf("块数应为 2：%d", Chunks(1000, 512))
	}
	if Throughput(1000, 500) != 2000 {
		t.Fatalf("吞吐应为 2000：%v", Throughput(1000, 500))
	}
	if Chunks(0, 10) != 0 || Chunks(10, 0) != 0 {
		t.Fatal("边界应为 0")
	}
	if Throughput(0, 10) != 0 || Throughput(10, 0) != 0 {
		t.Fatal("边界应为 0")
	}
}
