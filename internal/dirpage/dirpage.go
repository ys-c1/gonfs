// Package dirpage 做目录分页读取。
package dirpage

// Entry 是目录项。
type Entry struct {
	Name string
	Cookie int
}

// Page 返回一页目录项。
func Page(es []Entry, from, limit int) ([]Entry, error) {
	if from < 0 || limit <= 0 {
		return nil, errBad()
	}
	if from >= len(es) {
		return nil, nil
	}
	end := from + limit
	if end > len(es) {
		end = len(es)
	}
	return es[from:end], nil
}

type badErr struct{}

func (badErr) Error() string { return "参数非法" }

func errBad() error { return badErr{} }
