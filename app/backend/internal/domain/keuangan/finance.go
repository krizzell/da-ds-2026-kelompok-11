package keuangan

func (f *Finance) Report(week, kind string) (Report, bool) {
	for _, r := range f.Reports {
		if r.Week == week && r.Kind == kind {
			return r, true
		}
	}
	return Report{}, false
}
func (f *Finance) Plan(month, kind string) (Plan, bool) {
	for _, p := range f.Plans {
		if p.Month == month && p.Kind == kind {
			return p, true
		}
	}
	return Plan{}, false
}
func sum(rows []Row) int64 {
	var n int64
	for _, r := range rows {
		n += r.Amount
	}
	return n
}
func Sum(rows []Row) int64 { return sum(rows) }
