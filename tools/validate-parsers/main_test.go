package main

import (
	"os"
	"path/filepath"
	"testing"
)

func run(t *testing.T, body string) *report {
	t.Helper()
	path := filepath.Join(t.TempDir(), "p.json")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	r := &report{}
	checkFile(r, path, map[string]string{})
	return r
}

func TestValidFile(t *testing.T) {
	r := run(t, `{"format":"hlmt-parsers","version":1,"parsers":[{"name":"SSH: login","app":"^sshd","pattern":"^Accepted (?P<method>\\S+) for (?P<user>\\S+)","category":"login","sample":"<6>Nov 24 10:00:00 host sshd[1]: Accepted publickey for root from 192.168.1.10 port 5 ssh2"}]}`)
	if r.errors != 0 || r.warnings != 0 {
		t.Fatalf("errors=%d warnings=%d", r.errors, r.warnings)
	}
}

func TestErrors(t *testing.T) {
	cases := map[string]string{
		"bare list":     `[{"name":"x","pattern":"a","category":"c"}]`,
		"wrong format":  `{"format":"other","version":1,"parsers":[{"name":"x","pattern":"a","category":"c"}]}`,
		"newer version": `{"format":"hlmt-parsers","version":2,"parsers":[{"name":"x","pattern":"a","category":"c"}]}`,
		"unknown field": `{"format":"hlmt-parsers","version":1,"parsers":[{"name":"x","pattern":"a","category":"c","script":"rm -rf /"}]}`,
		"bad regex":     `{"format":"hlmt-parsers","version":1,"parsers":[{"name":"x","pattern":"(a","category":"c"}]}`,
		"lookahead":     `{"format":"hlmt-parsers","version":1,"parsers":[{"name":"x","pattern":"a(?=b)","category":"c"}]}`,
		"no category":   `{"format":"hlmt-parsers","version":1,"parsers":[{"name":"x","pattern":"a"}]}`,
		"bad action":    `{"format":"hlmt-parsers","version":1,"parsers":[{"name":"x","pattern":"a","category":"c","action":"delete"}]}`,
		"bad severity":  `{"format":"hlmt-parsers","version":1,"parsers":[{"name":"x","pattern":"a","category":"c","severity":9}]}`,
		"bad source":    `{"format":"hlmt-parsers","version":1,"parsers":[{"name":"x","pattern":"a","category":"c","source":"api"}]}`,
		"duplicate":     `{"format":"hlmt-parsers","version":1,"parsers":[{"name":"x","pattern":"a","category":"c"},{"name":"x","pattern":"b","category":"c"}]}`,
	}
	for name, body := range cases {
		if r := run(t, body); r.errors == 0 {
			t.Errorf("%s: want an error", name)
		}
	}
}

func TestSecurityMapping(t *testing.T) {
	file := func(sec string) string {
		return `{"format":"hlmt-parsers","version":1,"parsers":[{"name":"x","pattern":"threat (?P<threat>\\S+) from (?P<src>\\S+)","category":"c","sample":"threat worm from 203.0.113.9","security":` + sec + `}]}`
	}
	for name, c := range map[string]struct {
		sec              string
		errors, warnings int
	}{
		"good":              {`{"honeypot":"X","category":"alert","fields":{"src_ip":"src","signature":["threat","message"]},"message":"{{threat}}"}`, 0, 0},
		"no fields":         {`{"category":"alert"}`, 1, 0},
		"unknown field":     {`{"fields":{"attacker":"src"}}`, 1, 0},
		"unknown category":  {`{"category":"scary","fields":{"src_ip":"src"}}`, 1, 0},
		"unknown key":       {`{"fields":{"src_ip":"src"},"script":"x"}`, 1, 0},
		"name not captured": {`{"fields":{"src_ip":"source"}}`, 0, 1},
	} {
		if r := run(t, file(c.sec)); r.errors != c.errors || r.warnings != c.warnings {
			t.Errorf("%s: errors=%d warnings=%d, want %d and %d", name, r.errors, r.warnings, c.errors, c.warnings)
		}
	}
}

func TestDropNeedsNoCategory(t *testing.T) {
	r := run(t, `{"format":"hlmt-parsers","version":1,"parsers":[{"name":"x","pattern":"noise","action":"drop","sample":"noise"}]}`)
	if r.errors != 0 {
		t.Fatalf("errors=%d", r.errors)
	}
}

func TestWarnings(t *testing.T) {
	r := run(t, `{"format":"hlmt-parsers","version":1,"parsers":[{"name":"x","pattern":"^login","category":"c","sample":"<6>Nov 24 10:00:00 host app: logout by bob@realcorp.com from 8.26.56.26 mac 3c:22:fb:12:34:56"}]}`)
	if r.errors != 0 || r.warnings != 4 { // no match, email, public IP, MAC
		t.Fatalf("errors=%d warnings=%d", r.errors, r.warnings)
	}
}

func TestSplitSyslog(t *testing.T) {
	for line, want := range map[string][2]string{
		"<6>Nov 24 10:00:00 pve sshd[42]: Accepted x":      {"sshd", "Accepted x"},
		"<14>1 2026-11-24T10:00:00Z nas app 1 - - hello":   {"app", "hello"},
		"<190>123: *Nov 24 10:00:00.000: %SEC-6-X: list 1": {"123", "*Nov 24 10:00:00.000: %SEC-6-X: list 1"},
	} {
		app, msg := splitSyslog(line)
		if app != want[0] || msg != want[1] {
			t.Errorf("%q: got %q %q", line, app, msg)
		}
	}
}
