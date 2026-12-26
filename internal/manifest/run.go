package manifest

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/lorendw7/kyudai-llm-context-bridge/internal/ollama"
)

// Exit codes. 0, 2 and 5 mean the same as in internal/cli.
const (
	ExitOK          = 0 // the manifest was written, or nothing differs
	ExitDifferent   = 1 // verify found a difference
	ExitUsage       = 2 // invalid input, including a model Ollama does not have
	ExitUnavailable = 5 // Ollama unreachable, or no usable answer from it
)

// Config is everything Run needs from outside. cmd/bridgerun fills it from
// the environment; tests fill it directly.
type Config struct {
	OllamaURL  string // e.g. http://127.0.0.1:11434; loopback IP only
	RunnerPath string // this program's own file
	HTTP       *http.Client
	Now        func() time.Time
	Stdout     io.Writer
	Stderr     io.Writer
}

func writeUsage(w io.Writer) {
	fmt.Fprint(w, `usage:
  bridgerun manifest --config FILE --cases FILE --bridge FILE --out FILE
  bridgerun verify --manifest FILE --config FILE --cases FILE --bridge FILE

manifest records which code, models, configuration and cases a run uses, in a
new file. verify determines them again and names each one that differs.

environment:
  BRIDGE_OLLAMA_URL    Ollama on a loopback IP (default http://127.0.0.1:11434)

Results go to stdout; warnings and errors go to stderr.
exit codes: 0 written or same, 1 different, 2 invalid input, 5 Ollama
unreachable
`)
}

// Run executes one command and returns its exit code.
func Run(ctx context.Context, args []string, cfg Config) int {
	if cfg.Stdout == nil {
		cfg.Stdout = io.Discard
	}
	if cfg.Stderr == nil {
		cfg.Stderr = io.Discard
	}
	if cfg.HTTP == nil {
		cfg.HTTP = &http.Client{Timeout: 10 * time.Second}
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if len(args) == 0 {
		writeUsage(cfg.Stderr)
		return ExitUsage
	}

	switch args[0] {
	case "help", "-h", "--help":
		writeUsage(cfg.Stdout)
		return ExitOK
	case "manifest":
		return cfg.create(ctx, args[1:])
	case "verify":
		return cfg.verify(ctx, args[1:])
	default:
		fmt.Fprintf(cfg.Stderr, "error: unknown command %q\n", args[0])
		writeUsage(cfg.Stderr)
		return ExitUsage
	}
}

// fail prints err and picks its exit code.
func (cfg Config) fail(err error) int {
	fmt.Fprintln(cfg.Stderr, "error:", err)
	if errors.Is(err, errOllama) {
		return ExitUnavailable
	}
	return ExitUsage
}

// parse reads the flags; extra is the one that differs between the commands.
// Every flag is required.
func (cfg Config) parse(command, extra, usage string, args []string) (inputs, string, error) {
	var in inputs
	var other string
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	flags.SetOutput(io.Discard) // fail prints the error once
	flags.StringVar(&in.config, "config", "", "configuration of the run (JSON)")
	flags.StringVar(&in.cases, "cases", "", "case file (JSON)")
	flags.StringVar(&in.bridge, "bridge", "", "the bridge program")
	flags.StringVar(&other, extra, "", usage)
	if err := flags.Parse(args); err != nil {
		return in, "", fmt.Errorf("%s: %w (see bridgerun help)", command, err)
	}
	if flags.NArg() != 0 {
		return in, "", fmt.Errorf("%s takes only flags", command)
	}
	if in.config == "" || in.cases == "" || in.bridge == "" || other == "" {
		return in, "", fmt.Errorf("%s needs --config, --cases, --bridge and --%s", command, extra)
	}
	// The bridge's own check, so both accept the same addresses (S2-3).
	if _, err := ollama.NewClient(cfg.OllamaURL, nil); err != nil {
		return in, "", fmt.Errorf("BRIDGE_OLLAMA_URL: %w", err)
	}
	return in, other, nil
}

func (cfg Config) create(ctx context.Context, args []string) int {
	in, out, err := cfg.parse("manifest", "out", "new file for the manifest", args)
	if err != nil {
		return cfg.fail(err)
	}
	m, err := collect(ctx, cfg, in)
	if err != nil {
		return cfg.fail(err)
	}
	for _, name := range m.Config.Values.Models {
		if m.Models[name] == "" {
			return cfg.fail(fmt.Errorf("Ollama does not have the model %q (write it with its tag, such as qwen3:8b)", name))
		}
	}

	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return cfg.fail(err)
	}
	data = append(data, '\n')
	if err := writeNew(out, data); err != nil {
		return cfg.fail(err)
	}
	cfg.warn(m)
	// The manifest's own hash, as sha256sum prints it.
	fmt.Fprintf(cfg.Stdout, "%s  %s\n", hashOf(data), filepath.Base(out))
	return ExitOK
}

// writeNew never replaces a file: an earlier run keeps its record.
func writeNew(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err = errors.Join(err, f.Close()); err != nil {
		os.Remove(path) // half a manifest, created just above
	}
	return err
}

// warn points out what weakens the record while there is still time to
// rebuild before a run.
func (cfg Config) warn(m Manifest) {
	for _, p := range []struct {
		name    string
		program Program
	}{{"bridge", m.Bridge}, {"runner", m.Runner}} {
		if p.program.Commit.Missing != "" {
			fmt.Fprintf(cfg.Stderr, "warning: the commit of the %s is missing: %s\n", p.name, p.program.Commit.Missing)
		}
		if p.program.Modified.Value == "true" {
			fmt.Fprintf(cfg.Stderr, "warning: the %s was built with uncommitted or untracked files, so its commit alone does not identify the code\n", p.name)
		}
	}
}

func (cfg Config) verify(ctx context.Context, args []string) int {
	in, path, err := cfg.parse("verify", "manifest", "manifest to check", args)
	if err != nil {
		return cfg.fail(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg.fail(err)
	}
	var recorded Manifest
	if err := decodeStrict(data, &recorded); err != nil {
		return cfg.fail(fmt.Errorf("manifest %s: %w", filepath.Base(path), err))
	}
	if recorded.SchemaVersion != schemaVersion {
		return cfg.fail(fmt.Errorf("manifest %s: unsupported schema_version %q", filepath.Base(path), recorded.SchemaVersion))
	}

	// A model that Ollama no longer has is a difference here, not an error.
	current, err := collect(ctx, cfg, in)
	if err != nil {
		return cfg.fail(err)
	}
	lines, err := differences(recorded, current)
	if err != nil {
		return cfg.fail(err)
	}
	if len(lines) == 0 {
		fmt.Fprintf(cfg.Stdout, "same: nothing differs from %s\n", filepath.Base(path))
		return ExitOK
	}
	for _, line := range lines {
		fmt.Fprintln(cfg.Stdout, "different:", line)
	}
	return ExitDifferent
}
