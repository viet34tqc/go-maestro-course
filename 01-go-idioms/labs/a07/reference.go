package a07

type Set struct{ values map[string]struct{} }

func (s *Set) Add(v string) {
	if s.values == nil {
		s.values = make(map[string]struct{})
	}
	s.values[v] = struct{}{}
}
func (s *Set) Has(v string) bool { _, ok := s.values[v]; return ok }
func (s *Set) Len() int          { return len(s.values) }
