package dirpage

import "testing"

func TestDirpage(t *testing.T) {
	if _, err := Page(nil, -1, 10); err == nil {
		t.Fatal("负偏移应报错")
	}
	if _, err := Page(nil, 0, 0); err == nil {
		t.Fatal("零大小应报错")
	}
	es := []Entry{{Name: "a"}, {Name: "b"}, {Name: "c"}}
	got, err := Page(es, 1, 1)
	if err != nil || len(got) != 1 || got[0].Name != "b" {
		t.Fatalf("分页不对：%v %v", got, err)
	}
	if out, _ := Page(es, 5, 2); out != nil {
		t.Fatal("越界应返回空")
	}
}
