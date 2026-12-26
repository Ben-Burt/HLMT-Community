// Command validate-parsers checks HLMT parser files (format "hlmt-parsers",
// version 1) without running anything from them. Patterns are compiled with
// Go's regexp package (RE2), the same engine HLMT uses, which runs in linear
// time, so a hostile pattern can't hang the check.
//
// Usage:
//
//	validate-parsers [-warnings-as-errors] <file-or-dir>...
//
// It exits 1 if any file has an error. Warnings (samples that don't match,
// possible personal data in samples) are printed but don't fail the run
// unless -warnings-as-errors is given.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Limits match what HLMT accepts on import.
const (
	maxFileBytes   = 2 << 20 // HLMT's import upload limit
	maxPatternLen  = 2000
	maxNameLen     = 80
	maxCategoryLen = 40
	maxSampleLen   = 20000
	formatName     = "hlmt-parsers"
	formatVersion  = 1
)

type parserFile struct {
	Format   *string           `json:"format"`
	Version  *int              `json:"version"`
	Exported string            `json:"exported,omitempty"`
	Parsers  []json.RawMessage `json:"parsers"`
}

type parser struct {
	Group       string `json:"group,omitempty"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Source      string `json:"source,omitempty"`
	App         string `json:"app,omitempty"`
	Pattern     string `json:"pattern"`
	IgnoreCase  *bool  `json:"ignore_case,omitempty"`
	Category    string `json:"category,omitempty"`
	Severity    *int   `json:"severity,omitempty"`
	Action      string `json:"action,omitempty"`
	Enabled     *bool  `json:"enabled,omitempty"`
	Sample      string `json:"sample,omitempty"`
	// Security also files matches under Security (HLMT Pro, v0.4.6 and
	// later). Older versions ignore it.
	Security *securityMapping `json:"security,omitempty"`
}

// securityMapping says which parser fields fill a security event.
type securityMapping struct {
	Fields    map[string]paths `json:"fields"`
	Honeypot  string           `json:"honeypot,omitempty"`
	Redact    []string         `json:"redact,omitempty"`
	CountOnly []countOnly      `json:"count_only,omitempty"`
	Category  string           `json:"category,omitempty"`
	Message   string           `json:"message,omitempty"`
}

type countOnly struct {
	Honeypots []string `json:"honeypots,omitempty"`
	Field     string   `json:"field,omitempty"`
	Is        []string `json:"is,omitempty"`
	Not       []string `json:"not,omitempty"`
}

// paths is one field name or a list of them, tried in order.
type paths []string

func (p *paths) UnmarshalJSON(b []byte) error {
	var one string
	if json.Unmarshal(b, &one) == nil {
		*p = paths{one}
		return nil
	}
	var many []string
	if err := json.Unmarshal(b, &many); err != nil {
		return fmt.Errorf("security fields take a name or a list of names: %w", err)
	}
	*p = many
	return nil
}

// Security event fields and categories HLMT accepts.
var securityFields = set("ts", "honeypot", "category", "event_type", "severity", "src_ip", "src_port", "dst_ip",
	"dst_port", "transport", "protocol", "country", "asn", "as_org", "username", "signature", "cve",
	"malware_hash", "message")

var securityCategories = set("connection", "login", "command", "download", "alert", "web", "other")

func set(names ...string) map[string]bool {
	m := map[string]bool{}
	for _, n := range names {
		m[n] = true
	}
	return m
}

type report struct {
	errors, warnings int
	annotate         bool
}

func (r *report) add(level, file, msg string) {
	if level == "error" {
		r.errors++
	} else {
		r.warnings++
	}
	if r.annotate {
		// GitHub Actions workflow command. Escape per the runner's rules.
		esc := strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A").Replace(msg)
		fmt.Printf("::%s file=%s::%s\n", level, file, esc)
		return
	}
	fmt.Printf("%s: %s: %s\n", strings.ToUpper(level), file, msg)
}

func main() {
	strict := flag.Bool("warnings-as-errors", false, "fail on warnings too")
	flag.Parse()
	if flag.NArg() == 0 {
		fmt.Fprintln(os.Stderr, "usage: validate-parsers [-warnings-as-errors] <file-or-dir>...")
		os.Exit(2)
	}
	r := &report{annotate: os.Getenv("GITHUB_ACTIONS") == "true"}
	var files []string
	for _, arg := range flag.Args() {
		files = append(files, collect(r, arg)...)
	}
	sort.Strings(files)
	seen := map[string]string{} // name+pattern -> first file
	for _, f := range files {
		checkFile(r, f, seen)
	}
	fmt.Printf("Checked %d parser file(s): %d error(s), %d warning(s).\n", len(files), r.errors, r.warnings)
	if r.errors > 0 || (*strict && r.warnings > 0) {
		os.Exit(1)
	}
}

// collect lists the .json files under path. Anything else under a parsers
// directory, other than Markdown, is reported, so binaries or scripts
// can't slip in alongside parsers.
func collect(r *report, path string) []string {
	info, err := os.Lstat(path)
	if err != nil {
		r.add("error", path, err.Error())
		return nil
	}
	if !info.IsDir() {
		return []string{path}
	}
	var out []string
	filepath.WalkDir(path, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			r.add("error", p, err.Error())
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 {
			r.add("error", p, "symbolic links aren't allowed in the parser library")
			return nil
		}
		if d.IsDir() {
			return nil
		}
		switch strings.ToLower(filepath.Ext(p)) {
		case ".json":
			out = append(out, p)
		case ".md":
		default:
			r.add("error", p, "only .json parser files and .md notes belong under parsers/")
		}
		return nil
	})
	return out
}

func checkFile(r *report, path string, seen map[string]string) {
	info, err := os.Stat(path)
	if err != nil {
		r.add("error", path, err.Error())
		return
	}
	if info.Size() > maxFileBytes {
		r.add("error", path, fmt.Sprintf("file is %d bytes; HLMT imports files up to %d bytes", info.Size(), maxFileBytes))
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		r.add("error", path, err.Error())
		return
	}
	trimmed := bytes.TrimSpace(data)
	if bytes.HasPrefix(trimmed, []byte("[")) {
		r.add("error", path, `use the exported file format ({"format": "hlmt-parsers", "version": 1, "parsers": [...]}), not a bare list`)
		return
	}
	var f parserFile
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		r.add("error", path, "not valid parser JSON: "+err.Error())
		return
	}
	if dec.More() {
		r.add("error", path, "extra data after the JSON object")
		return
	}
	switch {
	case f.Format == nil || *f.Format != formatName:
		r.add("error", path, `"format" must be "hlmt-parsers"`)
		return
	case f.Version == nil || *f.Version != formatVersion:
		r.add("error", path, `"version" must be 1`)
		return
	case len(f.Parsers) == 0:
		r.add("error", path, `"parsers" must list at least one parser`)
		return
	}
	if f.Exported != "" {
		if _, err := time.Parse(time.RFC3339, f.Exported); err != nil {
			r.add("error", path, `"exported" must be an RFC 3339 time such as 2026-12-08T00:00:00Z`)
		}
	}
	names := map[string]bool{}
	for i, raw := range f.Parsers {
		where := fmt.Sprintf("parser %d", i+1)
		var p parser
		d := json.NewDecoder(bytes.NewReader(raw))
		d.DisallowUnknownFields()
		if err := d.Decode(&p); err != nil {
			r.add("error", path, fmt.Sprintf("parser %d: %v", i+1, err))
			continue
		}
		if n := strings.TrimSpace(p.Name); n != "" {
			where = fmt.Sprintf("parser %q", n)
			if names[n] {
				r.add("error", path, fmt.Sprintf("two parsers are called %q", n))
			}
			names[n] = true
			key := n + "\x00" + p.Pattern
			if first, ok := seen[key]; ok && first != path {
				r.add("warning", path, fmt.Sprintf("%q with the same pattern is already in %s", n, first))
			} else {
				seen[key] = path
			}
		}
		checkParser(r, path, where, p)
	}
}

func checkParser(r *report, file, where string, p parser) {
	fail := func(msg string) { r.add("error", file, where+": "+msg) }
	warn := func(msg string) { r.add("warning", file, where+": "+msg) }

	name := strings.TrimSpace(p.Name)
	category := strings.TrimSpace(p.Category)
	action := p.Action
	if action == "" {
		action = "tag"
	}
	switch {
	case name == "":
		fail(`"name" is required`)
	case len(name) > maxNameLen:
		fail(fmt.Sprintf(`"name" is over %d characters`, maxNameLen))
	}
	if p.Source != "" && p.Source != "syslog" && p.Source != "trap" {
		fail(fmt.Sprintf(`"source" must be "syslog", "trap" or left out, not %q`, p.Source))
	}
	if action != "tag" && action != "hide" && action != "drop" {
		fail(fmt.Sprintf(`"action" must be "tag", "hide" or "drop", not %q`, p.Action))
	}
	if category == "" && action != "drop" {
		fail(`"category" is required unless "action" is "drop"`)
	}
	if len(category) > maxCategoryLen {
		fail(fmt.Sprintf(`"category" is over %d characters`, maxCategoryLen))
	}
	if p.Severity != nil && (*p.Severity < -1 || *p.Severity > 7) {
		fail(`"severity" must be 0 to 7 (or left out to keep the event's own)`)
	}
	if len(p.Sample) > maxSampleLen {
		fail(fmt.Sprintf(`"sample" is over %d characters`, maxSampleLen))
	}
	if p.Group != "" {
		warn(`"group" is only used by HLMT's built-in starter pack and is ignored on import`)
	}

	flags := ""
	if p.IgnoreCase == nil || *p.IgnoreCase {
		flags = "(?i)"
	}
	var msgRe, appRe *regexp.Regexp
	var err error
	switch {
	case strings.TrimSpace(p.Pattern) == "":
		fail(`"pattern" is required`)
		return
	case len(p.Pattern) > maxPatternLen || len(p.App) > maxPatternLen:
		fail(fmt.Sprintf("keep patterns under %d characters", maxPatternLen))
		return
	}
	if msgRe, err = regexp.Compile(flags + p.Pattern); err != nil {
		fail("pattern: " + err.Error())
		return
	}
	if p.App != "" {
		if appRe, err = regexp.Compile(flags + p.App); err != nil {
			fail("app pattern: " + err.Error())
			return
		}
	}

	if p.Security != nil {
		checkSecurity(fail, warn, *p.Security, msgRe.SubexpNames())
	}

	if strings.TrimSpace(p.Sample) == "" {
		warn(`no "sample" lines: add one or more sanitised example log lines so reviewers can check the parser`)
		return
	}
	matched := false
	for _, line := range strings.Split(p.Sample, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		app, msg := splitSyslog(line)
		if appRe != nil && !appRe.MatchString(app) {
			continue
		}
		if msgRe.MatchString(msg) {
			matched = true
		}
	}
	if !matched {
		warn("none of the sample lines match the parser (checked the way a syslog line is split into app and message)")
	}
	for _, problem := range personalData(p.Sample) {
		warn("sample may not be sanitised: " + problem)
	}
}

// checkSecurity applies the checks HLMT makes on a security mapping, and
// warns about names the pattern doesn't capture.
func checkSecurity(fail, warn func(string), m securityMapping, groups []string) {
	if len(m.Fields) == 0 {
		fail(`"security" must map at least one field`)
	}
	known := set(groups...)
	for _, n := range []string{"message", "app", "sender"} {
		known[n] = true
	}
	keys := make([]string, 0, len(m.Fields))
	for k := range m.Fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		ps := m.Fields[k]
		if !securityFields[k] {
			fail(fmt.Sprintf(`"security" has an unknown field %q`, k))
		}
		if len(ps) == 0 || len(ps) > 8 {
			fail(fmt.Sprintf(`"security" field %q needs 1 to 8 names`, k))
		}
		for _, p := range ps {
			switch {
			case p == "" || len(p) > 128:
				fail(fmt.Sprintf(`"security" field %q has an empty or long name`, k))
			case !known[p]:
				warn(fmt.Sprintf(`"security" field %q uses %q, which the pattern doesn't capture`, k, p))
			}
		}
	}
	if m.Category != "" && !securityCategories[m.Category] {
		fail(fmt.Sprintf(`"security" has an unknown category %q`, m.Category))
	}
	if len(m.Message) > 512 {
		fail(`"security" message is over 512 characters`)
	}
	for _, c := range m.CountOnly {
		if c.Field != "" && !securityFields[c.Field] {
			fail(fmt.Sprintf(`"security" count_only has an unknown field %q`, c.Field))
		}
	}
}

// splitSyslog splits a syslog line into its app name and message, close
// enough to how HLMT reads one to check samples. It understands RFC 5424
// and RFC 3164 headers and lines with no header at all.
func splitSyslog(line string) (app, msg string) {
	line = strings.TrimRight(line, "\r\n")
	if strings.HasPrefix(line, "<") {
		if end := strings.IndexByte(line, '>'); end >= 2 && end <= 4 {
			if n, err := strconv.Atoi(line[1:end]); err == nil && n <= 191 {
				line = line[end+1:]
			}
		}
	}
	if strings.HasPrefix(line, "1 ") { // RFC 5424
		f := strings.SplitN(line, " ", 7)
		if len(f) >= 6 {
			app = dash(f[3])
			if len(f) == 7 {
				msg = skipStructuredData(f[6])
			}
			return app, strings.TrimPrefix(msg, "\ufeff")
		}
	}
	if bsdTime.MatchString(line) {
		line = line[16:]
		if host, rest, ok := strings.Cut(line, " "); ok && !strings.HasSuffix(host, ":") {
			line = rest
		}
	}
	colon := strings.Index(line, ": ")
	if colon <= 0 || colon > 64 || strings.ContainsAny(line[:colon], " =") {
		return "", line
	}
	app = line[:colon]
	if i := strings.IndexByte(app, '['); i > 0 {
		app = app[:i]
	}
	return app, line[colon+2:]
}

var bsdTime = regexp.MustCompile(`^(Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec) [ 0-9]\d \d\d:\d\d:\d\d `)

func dash(s string) string {
	if s == "-" {
		return ""
	}
	return s
}

// skipStructuredData drops RFC 5424 structured data ("-" or [..][..]).
func skipStructuredData(s string) string {
	if strings.HasPrefix(s, "- ") {
		return s[2:]
	}
	if s == "-" {
		return ""
	}
	for strings.HasPrefix(s, "[") {
		end := strings.Index(s, "]")
		if end < 0 {
			return s
		}
		s = s[end+1:]
	}
	return strings.TrimPrefix(s, " ")
}

var (
	emailRe = regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}`)
	ipv4Re  = regexp.MustCompile(`\b\d{1,3}(?:\.\d{1,3}){3}\b`)
	macRe   = regexp.MustCompile(`\b[0-9A-Fa-f]{2}(?:[:-][0-9A-Fa-f]{2}){5}\b`)
	keyRe   = regexp.MustCompile(`(?i)-----BEGIN [A-Z ]*PRIVATE KEY-----|\b(?:password|passwd|secret|token|community)\s*[=:]\s*["']?[^\s"',]{4,}`)
)

// Public addresses that are fine in examples: documentation ranges and
// well-known public resolvers.
var okPrefixes = []netip.Prefix{
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("1.1.1.1/32"),
	netip.MustParsePrefix("1.0.0.1/32"),
	netip.MustParsePrefix("8.8.8.8/32"),
	netip.MustParsePrefix("8.8.4.4/32"),
	netip.MustParsePrefix("9.9.9.9/32"),
}

// personalData lists things in a sample that look like real personal or
// network details. It's a hint for reviewers, not a guarantee.
func personalData(s string) []string {
	var out []string
	for _, e := range uniq(emailRe.FindAllString(s, -1)) {
		if !strings.HasSuffix(strings.ToLower(e), "@example.com") && !strings.HasSuffix(e, "@pam") {
			out = append(out, "email address "+e+" (use user@example.com)")
		}
	}
	for _, ip := range uniq(ipv4Re.FindAllString(s, -1)) {
		a, err := netip.ParseAddr(ip)
		if err != nil || a.IsPrivate() || a.IsLoopback() || a.IsUnspecified() || a.IsLinkLocalUnicast() || a.IsMulticast() {
			continue
		}
		ok := false
		for _, p := range okPrefixes {
			if p.Contains(a) {
				ok = true
				break
			}
		}
		if !ok {
			out = append(out, "public IP address "+ip+" (use 192.0.2.x, 198.51.100.x or 203.0.113.x)")
		}
	}
	for _, mac := range uniq(macRe.FindAllString(s, -1)) {
		first, _ := strconv.ParseUint(mac[:2], 16, 8)
		l := strings.ToLower(mac)
		if first&0x02 == 0 && l != "00:00:00:00:00:00" {
			out = append(out, "MAC address "+mac+" looks real (use a locally administered one such as 02:00:5e:00:00:01)")
		}
	}
	if keyRe.MatchString(s) {
		out = append(out, "looks like a password, token, community string or private key")
	}
	return out
}

func uniq(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}
