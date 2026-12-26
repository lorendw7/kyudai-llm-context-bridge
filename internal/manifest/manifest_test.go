package manifest

// S5-1: can code, model, configuration and cases be identified from the
// manifest, and does verify name exactly what changed? Ollama is a test-only
// fake and all content is synthetic.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"
	"testing"
	"time"
)

const (
	testConfig = `{"schema_version": "1", "models": ["model-a:1", "model-b:1"], "policies": ["full-history-v1"], "context_tokens": 8192, "repetitions": 3}`
	testCases  = `{"note": "synthetic", "cases": [{"id": "c1", "text": "the 12th"}, {"id": "c2", "text": "the 15th"}]}`
	testFolder = "synthetic-user-folder"
	// The SHA-256 of "abc" is a published test vector (FIPS 180-2).
	testBridge       = "abc"
	testBridgeSHA256 = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
)

// setup is one set of input files, in a folder whose name must never come out,
// and a fake Ollama.
type setup struct {
	t       *testing.T
	dir     string
	version string
	models  map[string]string
	url     string
	now     time.Time
}

func newSetup(t *testing.T) *setup {
	t.Helper()
	s := &setup{
		t: t, dir: filepath.Join(t.TempDir(), testFolder), version: "0.40.25",
		models: map[string]string{"model-a:1": "digest-a", "model-b:1": "digest-b", "unused:1": "digest-c"},
		now:    time.Date(2026, 12, 26, 12, 0, 0, 0, time.FixedZone("JST", 9*60*60)),
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/version":
			json.NewEncoder(w).Encode(map[string]string{"version": s.version})
		case "/api/tags":
			var list []map[string]string
			for name, digest := range s.models {
				list = append(list, map[string]string{"name": name, "digest": digest})
			}
			json.NewEncoder(w).Encode(map[string]any{"models": list})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	s.url = server.URL
	if err := os.Mkdir(s.dir, 0o700); err != nil {
		t.Fatal(err)
	}
	s.write("config.json", testConfig)
	s.write("cases.json", testCases)
	s.write("bridge", testBridge)
	return s
}

func (s *setup) path(name string) string { return filepath.Join(s.dir, name) }

func (s *setup) write(name, content string) {
	s.t.Helper()
	if err := os.WriteFile(s.path(name), []byte(content), 0o600); err != nil {
		s.t.Fatal(err)
	}
}

func (s *setup) read(name string) string {
	s.t.Helper()
	data, err := os.ReadFile(s.path(name))
	if err != nil {
		s.t.Fatal(err)
	}
	return string(data)
}

// run uses the test binary itself as the runner program.
func (s *setup) run(args ...string) (code int, stdout, stderr string) {
	s.t.Helper()
	self, err := os.Executable()
	if err != nil {
		s.t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	code = Run(context.Background(), args, Config{
		OllamaURL: s.url, RunnerPath: self, Stdout: &out, Stderr: &errOut,
		Now: func() time.Time { return s.now },
	})
	return code, out.String(), errOut.String()
}

func (s *setup) files(extra ...string) []string {
	return append([]string{"--config", s.path("config.json"), "--cases", s.path("cases.json"), "--bridge", s.path("bridge")}, extra...)
}

func (s *setup) create(out string) (int, string, string) {
	s.t.Helper()
	return s.run(append([]string{"manifest"}, s.files("--out", s.path(out))...)...)
}

func (s *setup) verify(name string) (int, string, string) {
	s.t.Helper()
	return s.run(append([]string{"verify"}, s.files("--manifest", s.path(name))...)...)
}

func (s *setup) mustCreate(out string) Manifest {
	s.t.Helper()
	if code, _, stderr := s.create(out); code != ExitOK {
		s.t.Fatalf("manifest: exit %d, %s", code, stderr)
	}
	var m Manifest
	if err := decodeStrict([]byte(s.read(out)), &m); err != nil {
		s.t.Fatal(err)
	}
	return m
}

// named returns the field names in verify's output, in order.
func named(t *testing.T, stdout string) []string {
	t.Helper()
	var names []string
	for _, line := range strings.Split(strings.TrimSpace(stdout), "\n") {
		rest, ok := strings.CutPrefix(line, "different: ")
		name, _, found := strings.Cut(rest, ": recorded ")
		if !ok || !found {
			t.Fatalf("unexpected line %q", line)
		}
		names = append(names, name)
	}
	return names
}

func TestManifestIdentifiesCodeModelConfigurationAndCases(t *testing.T) {
	s := newSetup(t)
	m := s.mustCreate("run.json")

	if m.SchemaVersion != "1" || m.CreatedAt != "2026-12-26T03:00:00Z" {
		t.Errorf("version %q, created %q; want 1 and the time in UTC", m.SchemaVersion, m.CreatedAt)
	}
	if m.Bridge.File != "bridge" || m.Bridge.SHA256 != testBridgeSHA256 {
		t.Errorf("bridge = %+v", m.Bridge)
	}
	if len(m.Runner.SHA256) != 64 || !strings.HasPrefix(m.Runner.GoVersion.Value, "go1.") {
		t.Errorf("runner = %+v", m.Runner)
	}
	if m.OllamaVersion != (Fact{Value: "0.40.25"}) {
		t.Errorf("Ollama version = %+v", m.OllamaVersion)
	}
	if want := map[string]string{"model-a:1": "digest-a", "model-b:1": "digest-b"}; !maps.Equal(m.Models, want) {
		t.Errorf("models = %v, want only the configured ones: %v", m.Models, want)
	}
	if m.Config.SHA256 != hashOf([]byte(testConfig)) || m.Config.Values.ContextTokens != 8192 || m.Config.Values.Repetitions != 3 {
		t.Errorf("config = %+v", m.Config)
	}
	if m.Cases.SHA256 != hashOf([]byte(testCases)) || m.Cases.Count != 2 {
		t.Errorf("cases = %+v", m.Cases)
	}
}

func TestTheSameInputsGiveTheSameManifest(t *testing.T) {
	s := newSetup(t)
	first := s.mustCreate("first.json")
	s.now = s.now.Add(time.Hour)
	second := s.mustCreate("second.json")

	if first.CreatedAt == second.CreatedAt {
		t.Error("the creation time did not move")
	}
	second.CreatedAt = first.CreatedAt
	a, _ := json.Marshal(first)
	b, _ := json.Marshal(second)
	if !bytes.Equal(a, b) {
		t.Errorf("the same inputs differ:\n%s\n%s", a, b)
	}
	if code, stdout, stderr := s.verify("first.json"); code != ExitOK || !strings.HasPrefix(stdout, "same:") {
		t.Errorf("verify: exit %d, %q, %q", code, stdout, stderr)
	}
}

func TestVerifyIgnoresARenamedFile(t *testing.T) {
	s := newSetup(t)
	s.mustCreate("run.json")
	s.write("other-name.json", testCases)
	code, stdout, stderr := s.run("verify", "--manifest", s.path("run.json"), "--config", s.path("config.json"),
		"--cases", s.path("other-name.json"), "--bridge", s.path("bridge"))
	if code != ExitOK {
		t.Errorf("exit %d, %q, %q", code, stdout, stderr)
	}
}

// Each change is exactly one byte, and verify names that input and no other.
func TestVerifyNamesTheInputThatChangedByOneByte(t *testing.T) {
	for _, tc := range []struct {
		name, file, from, to string
		want                 []string
	}{
		{"config, a space becomes a newline", "config.json", `"1", "models"`, "\"1\",\n\"models\"", []string{"config.sha256"}},
		{"config, a value", "config.json", `"repetitions": 3`, `"repetitions": 4`, []string{"config.sha256", "config.values.repetitions"}},
		{"cases", "cases.json", "the 12th", "the 13th", []string{"cases.sha256"}},
		{"bridge", "bridge", "abc", "abd", []string{"bridge.sha256"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newSetup(t)
			s.mustCreate("run.json")
			before := s.read(tc.file)
			after := strings.Replace(before, tc.from, tc.to, 1)
			if changed := bytesThatDiffer(before, after); changed != 1 {
				t.Fatalf("the test changes %d bytes, want 1", changed)
			}
			s.write(tc.file, after)

			code, stdout, stderr := s.verify("run.json")
			if code != ExitDifferent {
				t.Fatalf("exit %d, %q, %q", code, stdout, stderr)
			}
			if got := named(t, stdout); !slices.Equal(got, tc.want) {
				t.Errorf("named %v, want %v", got, tc.want)
			}
		})
	}
}

func bytesThatDiffer(a, b string) int {
	if len(a) != len(b) {
		return -1
	}
	n := 0
	for i := range len(a) {
		if a[i] != b[i] {
			n++
		}
	}
	return n
}

func TestVerifyNamesWhatChangedInOllama(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(s *setup)
		want   string
	}{
		{"another digest under the same name", func(s *setup) { s.models["model-b:1"] = "digest-x" },
			"different: models.model-b:1: recorded digest-b, now digest-x\n"},
		{"a model that is gone", func(s *setup) { delete(s.models, "model-a:1") },
			"different: models.model-a:1: recorded digest-a, now nothing\n"},
		{"another Ollama version", func(s *setup) { s.version = "0.41.0" },
			"different: ollama_version.value: recorded 0.40.25, now 0.41.0\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newSetup(t)
			s.mustCreate("run.json")
			tc.change(s)
			if code, stdout, stderr := s.verify("run.json"); code != ExitDifferent || stdout != tc.want {
				t.Errorf("exit %d, %q, %q; want %q", code, stdout, stderr, tc.want)
			}
		})
	}
}

func TestInvalidInputIsRefusedAndWritesNothing(t *testing.T) {
	replace := func(file, from, to string) func(*setup) {
		return func(s *setup) { s.write(file, strings.Replace(s.read(file), from, to, 1)) }
	}
	for _, tc := range []struct {
		name   string
		change func(s *setup)
		want   string // in the error
	}{
		{"a model Ollama does not have", func(s *setup) { delete(s.models, "model-b:1") }, `"model-b:1"`},
		{"an unknown configuration field", replace("config.json", `"repetitions"`, `"temperature": 0, "repetitions"`), "temperature"},
		{"another configuration version", replace("config.json", `"schema_version": "1"`, `"schema_version": "2"`), "schema_version"},
		{"no models", replace("config.json", `["model-a:1", "model-b:1"]`, `[]`), "models"},
		{"the same model twice", replace("config.json", `"model-b:1"`, `"model-a:1"`), "twice"},
		{"no policy", replace("config.json", `["full-history-v1"]`, `[" "]`), "policies"},
		{"no repetitions", replace("config.json", `"repetitions": 3`, `"repetitions": 0`), "repetitions"},
		{"text after the configuration", replace("config.json", `3}`, `3} {}`), "after the JSON value"},
		{"no cases array", replace("cases.json", `"cases"`, `"questions"`), `"cases"`},
		{"an empty cases array", func(s *setup) { s.write("cases.json", `{"cases": []}`) }, `"cases"`},
		{"no bridge file", func(s *setup) { os.Remove(s.path("bridge")) }, "bridge"},
		{"an Ollama that is not on loopback", func(s *setup) { s.url = "http://192.0.2.1:11434" }, "loopback"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newSetup(t)
			tc.change(s)
			code, stdout, stderr := s.create("run.json")
			if code != ExitUsage || stdout != "" || !strings.Contains(stderr, tc.want) {
				t.Errorf("exit %d, %q, %q; want exit 2 and an error naming %s", code, stdout, stderr, tc.want)
			}
			if _, err := os.Stat(s.path("run.json")); !os.IsNotExist(err) {
				t.Errorf("a manifest exists after a refusal (%v)", err)
			}
		})
	}
}

func TestAnExistingFileIsNeverOverwritten(t *testing.T) {
	s := newSetup(t)
	s.write("run.json", "an earlier record")
	if code, _, stderr := s.create("run.json"); code != ExitUsage || stderr == "" {
		t.Errorf("exit %d, %q", code, stderr)
	}
	if got := s.read("run.json"); got != "an earlier record" {
		t.Errorf("the earlier record became %q", got)
	}
}

func TestUsageErrors(t *testing.T) {
	s := newSetup(t)
	for _, args := range [][]string{
		nil, {"replay"}, {"manifest"}, {"manifest", "--unknown"},
		append([]string{"manifest"}, s.files()...),
		append([]string{"verify"}, s.files()...),
		append([]string{"manifest"}, s.files("--out", s.path("run.json"), "extra")...),
	} {
		if code, stdout, stderr := s.run(args...); code != ExitUsage || stdout != "" || stderr == "" {
			t.Errorf("%v: exit %d, %q, %q", args, code, stdout, stderr)
		}
	}
	if code, stdout, _ := s.run("help"); code != ExitOK || !strings.Contains(stdout, "bridgerun verify") {
		t.Errorf("help: exit %d, %q", code, stdout)
	}
}

func TestVerifyRefusesAnUnreadableManifest(t *testing.T) {
	s := newSetup(t)
	s.mustCreate("run.json")
	good := s.read("run.json")
	for name, bad := range map[string]string{
		"another version": strings.Replace(good, `"schema_version": "1"`, `"schema_version": "9"`, 1),
		"unknown field":   strings.Replace(good, `"created_at"`, `"extra": 1, "created_at"`, 1),
		"cut short":       good[:len(good)/2],
	} {
		s.write("run.json", bad)
		if code, stdout, stderr := s.verify("run.json"); code != ExitUsage || stdout != "" {
			t.Errorf("%s: exit %d, %q, %q", name, code, stdout, stderr)
		}
	}
}

func TestOllamaUnreachableOrUnusable(t *testing.T) {
	for name, answer := range map[string]http.HandlerFunc{
		"stopped":    nil,
		"HTTP 500":   func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusInternalServerError) },
		"not JSON":   func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "<html>") },
		"no digests": func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, `{"models": [{"name": "model-a:1"}]}`) },
	} {
		t.Run(name, func(t *testing.T) {
			s := newSetup(t)
			s.mustCreate("run.json")
			server := httptest.NewServer(answer)
			defer server.Close()
			if answer == nil {
				server.Close()
			}
			s.url = server.URL
			if code, _, stderr := s.create("new.json"); code != ExitUnavailable {
				t.Errorf("manifest: exit %d, %q", code, stderr)
			}
			if code, stdout, stderr := s.verify("run.json"); code != ExitUnavailable || stdout != "" {
				t.Errorf("verify: exit %d, %q, %q", code, stdout, stderr)
			}
		})
	}
}

func TestBuildFactsGiveAValueOrAReason(t *testing.T) {
	stamped := &debug.BuildInfo{GoVersion: "go1.26.0", Settings: []debug.BuildSetting{
		{Key: "vcs.revision", Value: "0123abcd"}, {Key: "vcs.modified", Value: "false"}}}
	goVersion, commit, modified := buildFacts(stamped)
	if goVersion.Value != "go1.26.0" || commit.Value != "0123abcd" || modified.Value != "false" {
		t.Errorf("stamped: %+v %+v %+v", goVersion, commit, modified)
	}

	goVersion, commit, modified = buildFacts(&debug.BuildInfo{GoVersion: "go1.26.0"})
	if goVersion.Value == "" || commit.Missing == "" || modified.Missing == "" {
		t.Errorf("without VCS: %+v %+v %+v", goVersion, commit, modified)
	}

	for _, fact := range []Fact{commit, modified} {
		if fact.Value != "" {
			t.Errorf("a missing fact has the value %q", fact.Value)
		}
	}
}

// The test binary has no VCS information and "abc" is not a Go program: both
// must say so in the file, and the user is warned before a run.
func TestMissingBuildInformationIsRecordedWithItsReason(t *testing.T) {
	s := newSetup(t)
	code, _, stderr := s.create("run.json")
	if code != ExitOK {
		t.Fatalf("exit %d, %q", code, stderr)
	}
	var m Manifest
	if err := json.Unmarshal([]byte(s.read("run.json")), &m); err != nil {
		t.Fatal(err)
	}
	const noVCS = "built without version control information"
	const notGo = "not a Go program, or its build information cannot be read"
	if m.Runner.Commit != (Fact{Missing: noVCS}) || m.Runner.Modified != (Fact{Missing: noVCS}) {
		t.Errorf("runner = %+v", m.Runner)
	}
	if m.Bridge.GoVersion != (Fact{Missing: notGo}) || m.Bridge.Commit != (Fact{Missing: notGo}) {
		t.Errorf("bridge = %+v", m.Bridge)
	}
	for _, program := range []string{"bridge", "runner"} {
		if !strings.Contains(stderr, fmt.Sprintf("the commit of the %s is missing", program)) {
			t.Errorf("no warning about the %s: %q", program, stderr)
		}
	}

	s.version = ""
	if m := s.mustCreate("no-version.json"); m.OllamaVersion.Value != "" || m.OllamaVersion.Missing == "" {
		t.Errorf("Ollama version = %+v", m.OllamaVersion)
	}
}

func TestAProgramBuiltFromModifiedSourceIsPointedOut(t *testing.T) {
	var stderr bytes.Buffer
	cfg := Config{Stderr: &stderr}
	clean := Program{Commit: Fact{Value: "0123abcd"}, Modified: Fact{Value: "false"}}
	cfg.warn(Manifest{Bridge: clean, Runner: clean})
	if stderr.Len() != 0 {
		t.Errorf("a clean build is warned about: %q", stderr.String())
	}
	dirty := clean
	dirty.Modified.Value = "true"
	cfg.warn(Manifest{Bridge: dirty, Runner: clean})
	if got := stderr.String(); strings.Count(got, "\n") != 1 || !strings.Contains(got, "the bridge") {
		t.Errorf("got %q", got)
	}
}

// Every file is given by an absolute path, and only base names come out.
func TestNoPathAppearsInTheOutput(t *testing.T) {
	s := newSetup(t)
	_, stdout, _ := s.create("run.json")
	m := s.mustCreate("again.json")
	values, err := flatten(m)
	if err != nil {
		t.Fatal(err)
	}
	for name, value := range values {
		if strings.ContainsAny(value, `/\`) {
			t.Errorf("%s holds a path: %q", name, value)
		}
	}
	s.write("cases.json", strings.Replace(testCases, "12th", "13th", 1))
	_, verified, _ := s.verify("run.json")
	if stdout == "" || verified == "" {
		t.Fatal("nothing was printed, so nothing was checked")
	}
	for _, text := range []string{s.read("run.json"), stdout, verified} {
		if strings.Contains(text, testFolder) || strings.ContainsAny(text, `/\`) {
			t.Errorf("a path appears in %q", text)
		}
	}
}

func TestLargeNumbersAreComparedAsWritten(t *testing.T) {
	values, err := flatten(Manifest{Config: ConfigFile{Values: RunConfig{ContextTokens: 1000000}}})
	if err != nil || values["config.values.context_tokens"] != "1000000" {
		t.Errorf("got %q, %v", values["config.values.context_tokens"], err)
	}
}
