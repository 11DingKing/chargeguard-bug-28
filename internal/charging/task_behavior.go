package charging

import "errors"

var ErrRowsExhausted = errors.New("rows exhausted")

type RowPool struct {
	open  int
	limit int
}
type ReportRows struct {
	pool   *RowPool
	closed bool
}

func NewRowPool(limit int) *RowPool { return &RowPool{limit: limit} }
func (p *RowPool) Query() (*ReportRows, error) {
	if p.open >= p.limit {
		return nil, ErrRowsExhausted
	}
	p.open++
	return &ReportRows{pool: p}, nil
}
func (r *ReportRows) Close() {
	if r != nil && !r.closed {
		r.closed = true
		r.pool.open--
	}
}
func (p *RowPool) Open() int { return p.open }
func WithReportRows(p *RowPool, fn func(*ReportRows) error) error {
	rows, err := p.Query()
	if err != nil {
		return err
	}
	defer rows.Close()
	return fn(rows)
}
