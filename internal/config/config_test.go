package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func load(t *testing.T, body string) (*Config, error) {
	t.Helper()
	p := filepath.Join(t.TempDir(), "c.yaml")
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return Load(p)
}

func TestSampleIsValid(t *testing.T) {
	c, err := load(t, Sample)
	if err != nil {
		t.Fatal(err)
	}
	if c.Instances[0].Spawn != "same-dir" || !strings.HasSuffix(c.Instances[0].Dir, filepath.FromSlash("projects/example")) {
		t.Fatalf("unexpected %+v", c.Instances[0])
	}
}

func TestRejects(t *testing.T) {
	cases := map[string]string{
		"same dir":      "instances:\n- {name: a, agent: claude, dir: ~/x}\n- {name: b, agent: claude, dir: ~/x/}\n",
		"dup name":      "instances:\n- {name: a, agent: claude, dir: /x}\n- {name: a, agent: claude, dir: /y}\n",
		"bad agent":     "instances:\n- {name: a, agent: foo}\n",
		"relative dir":  "instances:\n- {name: a, agent: claude, dir: rel}\n",
		"bad name":      "instances:\n- {name: 'a b', agent: claude, dir: /x}\n",
		"agy with dir":  "instances:\n- {name: a, agent: agy, dir: /x}\n",
		"two agy":       "instances:\n- {name: a, agent: agy}\n- {name: b, agent: agy}\n",
		"unknown field": "instances:\n- {name: a, agent: claude, dir: /x, capacityy: 3}\n",
		"empty":         "instances: []\n",
	}
	for name, body := range cases {
		if _, err := load(t, body); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}

func TestDisabledMayShareDir(t *testing.T) {
	d := strings.ReplaceAll(t.TempDir(), `\`, `/`)
	if _, err := load(t, "instances:\n- {name: a, agent: claude, dir: '"+d+"'}\n- {name: b, agent: claude, dir: '"+d+"', disabled: true}\n"); err != nil {
		t.Fatal(err)
	}
}
