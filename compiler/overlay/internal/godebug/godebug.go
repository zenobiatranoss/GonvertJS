// package godebug stands in for go's internal/godebug, which reads settings
// the runtime keeps. nothing here is set, so every setting has its default.
package godebug

type Setting struct {
	name string
}

func New(name string) *Setting {
	return &Setting{name: name}
}

func (s *Setting) Name() string {
	if len(s.name) > 0 && s.name[0] == '#' {
		return s.name[1:]
	}
	return s.name
}

func (s *Setting) Undocumented() bool {
	return len(s.name) > 0 && s.name[0] == '#'
}

func (s *Setting) String() string {
	return s.Name() + "=" + s.Value()
}

func (s *Setting) IncNonDefault() {}

func (s *Setting) Value() string {
	return ""
}
