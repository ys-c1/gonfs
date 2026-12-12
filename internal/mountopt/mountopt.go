// Package mountopt 做挂载选项协商。
package mountopt

// Opt 是挂载选项。
type Opt struct {
	Name  string
	Value string
}

// Merge 合并选项，后者覆盖前者。
func Merge(a, b []Opt) []Opt {
	out := append([]Opt(nil), a...)
	for _, o := range b {
		replaced := false
		for i := range out {
			if out[i].Name == o.Name {
				out[i] = o
				replaced = true
				break
			}
		}
		if !replaced {
			out = append(out, o)
		}
	}
	return out
}

// Has 判断选项是否存在。
func Has(os []Opt, name string) bool {
	for _, o := range os {
		if o.Name == name {
			return true
		}
	}
	return false
}
