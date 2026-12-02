package config

import "testing"

type staticLoader struct{ cfg Config }

func (s staticLoader) Load(string) (Config, error) { return s.cfg, nil }

func TestLoader(t *testing.T) {
	var l Loader = staticLoader{cfg: Default()}
	cfg, err := l.Load("config.json")
	if err != nil || cfg.ModuleFormat == "" {
		t.Fatalf("unexpected: %#v %v", cfg, err)
	}
}
