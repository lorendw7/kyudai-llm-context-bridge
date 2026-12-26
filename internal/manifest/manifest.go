// Package manifest answers "which code and model produced this result?"
// (S5-1). It writes the hashes and versions behind a run into one JSON file
// and can later name exactly which of them no longer match.
//
// The field list is a proposal; the user decides it. To change it, change
// Manifest and collect. verify compares every field on its own, except those
// in notCompared, so a new field needs no more code there.
package manifest

import (
	"bytes"
	"context"
	"crypto/sha256"
	"debug/buildinfo"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"
	"time"
)

const schemaVersion = "1"

// Manifest is the record of one run. It holds file base names only: no paths,
// host names, user names or secrets.
type Manifest struct {
	SchemaVersion string            `json:"schema_version"`
	CreatedAt     string            `json:"created_at"` // UTC
	Bridge        Program           `json:"bridge"`
	Runner        Program           `json:"runner"`
	OllamaVersion Fact              `json:"ollama_version"`
	Models        map[string]string `json:"models"` // name to digest
	Config        ConfigFile        `json:"config"`
	Cases         CaseFile          `json:"cases"`
}

// notCompared may differ although the run would be the same: when the
// manifest was made, and what the files happened to be called.
var notCompared = map[string]bool{
	"created_at": true, "bridge.file": true, "runner.file": true, "config.file": true, "cases.file": true,
}

// Fact is something that cannot always be determined. Exactly one field is
// set: the value, or the reason there is none. It is never left blank.
type Fact struct {
	Value   string `json:"value,omitempty"`
	Missing string `json:"missing,omitempty"`
}

func factOr(value, reason string) Fact {
	if value == "" {
		return Fact{Missing: reason}
	}
	return Fact{Value: value}
}

// Program identifies one executable. The SHA-256 always exists; the other
// three are what the Go toolchain wrote into the file when it built it.
type Program struct {
	File      string `json:"file"`
	SHA256    string `json:"sha256"`
	GoVersion Fact   `json:"go_version"`
	Commit    Fact   `json:"commit"`
	Modified  Fact   `json:"modified"` // "true": built with uncommitted or untracked files present
}

type ConfigFile struct {
	File   string    `json:"file"`
	SHA256 string    `json:"sha256"`
	Values RunConfig `json:"values"`
}

type CaseFile struct {
	File   string `json:"file"`
	SHA256 string `json:"sha256"`
	Count  int    `json:"count"`
}

// RunConfig is the versioned configuration of a run.
type RunConfig struct {
	SchemaVersion string   `json:"schema_version"`
	Models        []string `json:"models"`   // as Ollama lists them, with the tag
	Policies      []string `json:"policies"` // context policies (S3-4a, S3-4)
	ContextTokens int      `json:"context_tokens"`
	Repetitions   int      `json:"repetitions"`
}

func (c RunConfig) validate() error {
	if c.SchemaVersion != "1" {
		return fmt.Errorf("unsupported schema_version %q", c.SchemaVersion)
	}
	if err := checkNames("models", c.Models); err != nil {
		return err
	}
	if err := checkNames("policies", c.Policies); err != nil {
		return err
	}
	if c.ContextTokens < 1 || c.Repetitions < 1 {
		return errors.New("context_tokens and repetitions must be at least 1")
	}
	return nil
}

func checkNames(field string, names []string) error {
	if len(names) == 0 {
		return fmt.Errorf("%s must name at least one", field)
	}
	for i, name := range names {
		if name == "" || name != strings.TrimSpace(name) {
			return fmt.Errorf("%s has an empty name or one with spaces around it", field)
		}
		if slices.Contains(names[:i], name) {
			return fmt.Errorf("%s lists %q twice", field, name)
		}
	}
	return nil
}

// decodeStrict accepts one JSON value and refuses unknown fields.
func decodeStrict(data []byte, into any) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(into); err != nil {
		return err
	}
	if _, err := decoder.Token(); err != io.EOF {
		return errors.New("there is more after the JSON value")
	}
	return nil
}

// readConfig and readCases hash the same bytes they parse, so the hash cannot
// belong to another version of the file.
func readConfig(path string) (ConfigFile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return ConfigFile{}, err
	}
	file := ConfigFile{File: filepath.Base(path), SHA256: hashOf(data)}
	if err := decodeStrict(data, &file.Values); err != nil {
		return ConfigFile{}, fmt.Errorf("configuration %s: %w", file.File, err)
	}
	if err := file.Values.validate(); err != nil {
		return ConfigFile{}, fmt.Errorf("configuration %s: %w", file.File, err)
	}
	return file, nil
}

// readCases needs only the top-level "cases" array; what a case looks like is
// decided elsewhere (S5-2, S6-2).
func readCases(path string) (CaseFile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return CaseFile{}, err
	}
	file := CaseFile{File: filepath.Base(path), SHA256: hashOf(data)}
	var content struct {
		Cases []json.RawMessage `json:"cases"`
	}
	if err := json.Unmarshal(data, &content); err != nil {
		return CaseFile{}, fmt.Errorf("case file %s: %w", file.File, err)
	}
	if len(content.Cases) == 0 {
		return CaseFile{}, fmt.Errorf("case file %s: needs a \"cases\" array with at least one case", file.File)
	}
	file.Count = len(content.Cases)
	return file, nil
}

func hashOf(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// readProgram hashes an executable and reads its build information through the
// same open file.
func readProgram(path string) (Program, error) {
	f, err := os.Open(path)
	if err != nil {
		return Program{}, err
	}
	defer f.Close()

	hash := sha256.New()
	if _, err := io.Copy(hash, f); err != nil {
		return Program{}, err
	}
	program := Program{File: filepath.Base(path), SHA256: hex.EncodeToString(hash.Sum(nil))}
	info, err := buildinfo.Read(f)
	if err != nil {
		info = nil // the reason below is fixed text, so no path can leak through an error
	}
	program.GoVersion, program.Commit, program.Modified = buildFacts(info)
	return program, nil
}

// buildFacts never guesses: "go run", "go test" and -buildvcs=false leave out
// the commit, and a file that is not a Go program has none of the three.
func buildFacts(info *debug.BuildInfo) (goVersion, commit, modified Fact) {
	if info == nil {
		none := Fact{Missing: "not a Go program, or its build information cannot be read"}
		return none, none, none
	}
	settings := make(map[string]string)
	for _, s := range info.Settings {
		settings[s.Key] = s.Value
	}
	const noVCS = "built without version control information"
	return factOr(info.GoVersion, "the build information names no Go version"),
		factOr(settings["vcs.revision"], noVCS),
		factOr(settings["vcs.modified"], noVCS)
}

// errOllama marks a server that cannot be reached or gives no usable answer.
var errOllama = errors.New("Ollama is unreachable or gave no usable answer")

const maxResponseBytes = 4 << 20

func getJSON(ctx context.Context, client *http.Client, url string, into any) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	response, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("%w: %v", errOllama, err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("%w: HTTP %d", errOllama, response.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, maxResponseBytes)).Decode(into); err != nil {
		return fmt.Errorf("%w: %v", errOllama, err)
	}
	return nil
}

// readModels returns the digest of each wanted model that Ollama has. The
// caller decides what an absent one means.
func readModels(ctx context.Context, client *http.Client, base string, wanted []string) (map[string]string, error) {
	var tags struct {
		Models []struct {
			Name   string `json:"name"`
			Digest string `json:"digest"`
		} `json:"models"`
	}
	if err := getJSON(ctx, client, base+"/api/tags", &tags); err != nil {
		return nil, err
	}
	found := make(map[string]string)
	for _, m := range tags.Models {
		if !slices.Contains(wanted, m.Name) {
			continue
		}
		if m.Digest == "" {
			// Unlike a commit, nothing else in the manifest could replace it.
			return nil, fmt.Errorf("%w: no digest for %s", errOllama, m.Name)
		}
		found[m.Name] = m.Digest
	}
	return found, nil
}

// inputs are the files named on the command line.
type inputs struct{ config, cases, bridge string }

// collect determines every field from its source. The manifest command writes
// the result; verify compares it with what was written before.
func collect(ctx context.Context, cfg Config, in inputs) (Manifest, error) {
	m := Manifest{SchemaVersion: schemaVersion, CreatedAt: cfg.Now().UTC().Format(time.RFC3339)}
	var err error
	if m.Config, err = readConfig(in.config); err != nil {
		return Manifest{}, err
	}
	if m.Cases, err = readCases(in.cases); err != nil {
		return Manifest{}, err
	}
	if m.Bridge, err = readProgram(in.bridge); err != nil {
		return Manifest{}, err
	}
	if m.Runner, err = readProgram(cfg.RunnerPath); err != nil {
		return Manifest{}, err
	}

	base := strings.TrimRight(cfg.OllamaURL, "/")
	var version struct {
		Version string `json:"version"`
	}
	if err := getJSON(ctx, cfg.HTTP, base+"/api/version", &version); err != nil {
		return Manifest{}, err
	}
	m.OllamaVersion = factOr(version.Version, "Ollama reported no version")
	if m.Models, err = readModels(ctx, cfg.HTTP, base, m.Config.Values.Models); err != nil {
		return Manifest{}, err
	}
	return m, nil
}

// flatten lists a manifest's values by path, such as
// "config.values.context_tokens".
func flatten(m Manifest) (map[string]string, error) {
	data, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // keep 1000000 from becoming 1e+06
	var tree any
	if err := decoder.Decode(&tree); err != nil {
		return nil, err
	}
	values := make(map[string]string)
	var walk func(path string, node any)
	walk = func(path string, node any) {
		switch node := node.(type) {
		case map[string]any:
			for key, child := range node {
				walk(strings.TrimPrefix(path+"."+key, "."), child)
			}
		case []any:
			for i, child := range node {
				walk(fmt.Sprintf("%s[%d]", path, i), child)
			}
		default:
			values[path] = fmt.Sprint(node)
		}
	}
	walk("", tree)
	return values, nil
}

// differences names every compared field whose recorded value is not the
// current one, in a fixed order.
func differences(recorded, current Manifest) ([]string, error) {
	was, err := flatten(recorded)
	if err != nil {
		return nil, err
	}
	now, err := flatten(current)
	if err != nil {
		return nil, err
	}
	all := maps.Clone(was)
	maps.Copy(all, now)

	var lines []string
	for _, name := range slices.Sorted(maps.Keys(all)) {
		if was[name] != now[name] && !notCompared[name] {
			lines = append(lines, fmt.Sprintf("%s: recorded %s, now %s", name, orNothing(was[name]), orNothing(now[name])))
		}
	}
	return lines, nil
}

func orNothing(value string) string {
	if value == "" {
		return "nothing"
	}
	return value
}
