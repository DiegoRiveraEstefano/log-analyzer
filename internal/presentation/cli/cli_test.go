package cli

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DiegoRiveraEstefano/log-analyzer/internal/domain"
	"github.com/DiegoRiveraEstefano/log-analyzer/internal/infrastructure/exporter"
	"github.com/DiegoRiveraEstefano/log-analyzer/internal/infrastructure/parser"
	"github.com/DiegoRiveraEstefano/log-analyzer/internal/infrastructure/source"
	"github.com/DiegoRiveraEstefano/log-analyzer/internal/usecase"
)

func testDeps(t *testing.T) Dependencies {
	t.Helper()
	p := parser.NewCompositeParser()
	s := source.NewFileSystemSource(p)
	reg := exporter.NewDefaultRegistry()
	return Dependencies{
		LoadUC:   usecase.NewLoadUseCase(s),
		FilterUC: usecase.NewFilterUseCase(),
		FreqUC:   usecase.NewFrequencyUseCase(),
		ExportUC: usecase.NewExportUseCase(reg),
		LaunchTUI: func([]domain.LogEntry, []string, domain.FilterQuery, []domain.LoadWarning) error {
			return nil
		},
	}
}

func TestCLISearchStatsInspectExport(t *testing.T) {
	logsDir := filepath.Join("..", "..", "..", "testdata", "logs")
	deps := testDeps(t)

	run := func(stdin string, args ...string) (string, string, error) {
		cmd := NewRootCmd(deps)
		var stdout, stderr bytes.Buffer
		cmd.SetOut(&stdout)
		cmd.SetErr(&stderr)
		if stdin != "" {
			cmd.SetIn(strings.NewReader(stdin))
		}
		cmd.SetArgs(args)
		err := cmd.Execute()
		return stdout.String(), stderr.String(), err
	}

	// Search by level.
	out, _, err := run("", "search", logsDir, "--level", "ERROR", "-o", "grep")
	if err != nil {
		t.Fatalf("search ERROR failed: %v", err)
	}
	if !strings.Contains(out, "payment gateway timeout") || !strings.Contains(out, "access.log:") {
		t.Fatalf("unexpected search grep output:\n%s", out)
	}

	// Search via stdin pipe.
	stdinData := `{"level":"INFO","msg":"ok"}` + "\n" + `{"level":"ERROR","msg":"stdin boom"}` + "\n"
	out, _, err = run(stdinData, "search", "-", "--level", "ERROR", "-o", "raw")
	if err != nil {
		t.Fatalf("stdin search failed: %v", err)
	}
	if !strings.Contains(out, "stdin boom") || strings.Contains(out, `"ok"`) {
		t.Fatalf("unexpected stdin search output:\n%s", out)
	}

	// Stats.
	out, _, err = run("", "stats", logsDir, "--top", "5")
	if err != nil {
		t.Fatalf("stats failed: %v", err)
	}
	if !strings.Contains(out, "Frequency Analysis") || !strings.Contains(out, "ERROR") {
		t.Fatalf("unexpected stats output:\n%s", out)
	}

	// Inspect single line.
	appFile := filepath.Join(logsDir, "app.jsonl")
	out, _, err = run("", "inspect", appFile, "--line", "4")
	if err != nil {
		t.Fatalf("inspect failed: %v", err)
	}
	if !strings.Contains(out, "9876543210123") || !strings.Contains(out, "Formatted JSON:") {
		t.Fatalf("unexpected inspect output:\n%s", out)
	}

	// Export to file.
	outPath := filepath.Join(t.TempDir(), "errors.json")
	_, stderr, err := run("", "export", logsDir, "-q", "level:error,warn", "-f", "json", "-o", outPath)
	if err != nil {
		t.Fatalf("export failed: %v", err)
	}
	if !strings.Contains(stderr, "Exported") {
		t.Fatalf("expected export confirmation in stderr, got %q", stderr)
	}
}

func TestCLIVersionAndInvertShorthand(t *testing.T) {
	deps := testDeps(t)
	deps.BuildInfo = BuildInfo{
		Version: "v1.2.3",
		Commit:  "abc1234",
		Date:    "2026-12-31T12:00:00Z",
	}

	// Verify --version flag.
	cmdFlag := NewRootCmd(deps)
	var flagOut bytes.Buffer
	cmdFlag.SetOut(&flagOut)
	cmdFlag.SetErr(&flagOut)
	cmdFlag.SetArgs([]string{"--version"})
	if err := cmdFlag.Execute(); err != nil {
		t.Fatalf("--version failed: %v", err)
	}
	if !strings.Contains(flagOut.String(), "v1.2.3 (commit abc1234, built 2026-12-31T12:00:00Z)") {
		t.Fatalf("unexpected --version output: %q", flagOut.String())
	}

	// Verify version subcommand.
	cmdSub := NewRootCmd(deps)
	var subOut bytes.Buffer
	cmdSub.SetOut(&subOut)
	cmdSub.SetArgs([]string{"version"})
	if err := cmdSub.Execute(); err != nil {
		t.Fatalf("version subcommand failed: %v", err)
	}
	if !strings.Contains(subOut.String(), "log-analyzer v1.2.3 (commit abc1234, built 2026-12-31T12:00:00Z)") {
		t.Fatalf("unexpected version subcommand output: %q", subOut.String())
	}

	// Verify -v still works as --invert-match without colliding with --version.
	cmdInvert := NewRootCmd(deps)
	var invOut bytes.Buffer
	cmdInvert.SetOut(&invOut)
	cmdInvert.SetIn(strings.NewReader("{\"level\":\"INFO\",\"msg\":\"keep\"}\n{\"level\":\"ERROR\",\"msg\":\"drop\"}\n"))
	cmdInvert.SetArgs([]string{"search", "-", "--level", "ERROR", "-v", "-o", "raw"})
	if err := cmdInvert.Execute(); err != nil {
		t.Fatalf("search -v failed: %v", err)
	}
	if !strings.Contains(invOut.String(), "keep") || strings.Contains(invOut.String(), "drop") {
		t.Fatalf("unexpected -v invert output: %q", invOut.String())
	}
}
