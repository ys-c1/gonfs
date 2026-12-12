package mountopt

import "testing"

func TestMountopt(t *testing.T) {
	a := []Opt{{Name: "vers", Value: "3"}}
	b := []Opt{{Name: "vers", Value: "4"}, {Name: "ro", Value: "1"}}
	out := Merge(a, b)
	if len(out) != 2 {
		t.Fatalf("合并应为 2 项：%v", out)
	}
	if out[0].Value != "4" {
		t.Fatalf("应被覆盖为 4：%v", out)
	}
	if !Has(out, "ro") {
		t.Fatal("应含 ro")
	}
	if Has(out, "rw") {
		t.Fatal("不应含 rw")
	}
}
