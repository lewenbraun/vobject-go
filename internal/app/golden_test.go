package app

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const (
	inputPlaceholder     = "INPUT"
	directoryPlaceholder = "{dir}"
)

var casesRoots = []string{"../../testdata/cases", "../../testdata/cases-mutants"}

type goldenCase struct {
	name     string
	dir      string
	argv     []string
	stdout   []byte
	stderr   []byte
	exitCode int
}

func TestGoldenCases(t *testing.T) {
	t.Parallel()

	for _, golden := range loadGoldenCases(t) {
		t.Run(golden.name, func(t *testing.T) {
			t.Parallel()

			runGoldenCase(t, golden)
		})
	}
}

var generatedValuePatterns = []*regexp.Regexp{
	regexp.MustCompile(`[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}`),
	regexp.MustCompile(`DTSTAMP:[0-9]{8}T[0-9]{6}Z`),
	regexp.MustCompile(`[0-9a-f]{40}-vobjectimport`),
}

var maskedSuites = []string{"repair", "birthdays", "split", "itip", "freebusy"}

func maskGeneratedValues(output []byte, suite string) []byte {
	if !slices.ContainsFunc(maskedSuites, func(prefix string) bool { return strings.HasPrefix(suite, prefix) }) {
		return output
	}

	for _, pattern := range generatedValuePatterns {
		output = pattern.ReplaceAll(output, []byte("<generated>"))
	}

	return output
}

func runGoldenCase(t *testing.T, golden goldenCase) {
	t.Helper()

	if reason, err := os.ReadFile(filepath.Join(golden.dir, "skip")); err == nil {
		t.Skip(strings.TrimSpace(string(reason)))
	}

	var stdout, stderr bytes.Buffer
	code := Run(golden.argv, strings.NewReader(""), &stdout, &stderr)
	if code != golden.exitCode {
		t.Errorf("exit code = %d, want %d", code, golden.exitCode)
	}

	suite := strings.SplitN(golden.name, string(filepath.Separator), 2)[0]
	got, want := maskGeneratedValues(stdout.Bytes(), suite), maskGeneratedValues(golden.stdout, suite)
	if !bytes.Equal(got, want) {
		t.Errorf("stdout mismatch\n--- got ---\n%s\n--- want ---\n%s", got, want)
	}

	if !bytes.Equal(stderr.Bytes(), golden.stderr) {
		t.Errorf("stderr mismatch\n--- got ---\n%q\n--- want ---\n%q", stderr.String(), golden.stderr)
	}
}

func loadGoldenCases(t *testing.T) []goldenCase {
	t.Helper()

	cases := []goldenCase{}
	for _, root := range casesRoots {
		commandFiles, err := filepath.Glob(filepath.Join(root, "*", "*", "cmd"))
		if err != nil {
			t.Fatalf("glob: %v", err)
		}

		for _, commandFile := range commandFiles {
			cases = append(cases, readGoldenCase(t, root, filepath.Dir(commandFile)))
		}
	}

	return cases
}

func readGoldenCase(t *testing.T, root, dir string) goldenCase {
	t.Helper()

	relative, _ := filepath.Rel(root, dir)
	exitCode, err := strconv.Atoi(strings.TrimSpace(readGoldenFile(t, dir, "exit")))
	if err != nil {
		t.Fatalf("%s: exit: %v", dir, err)
	}

	return goldenCase{
		name:     relative,
		dir:      dir,
		argv:     goldenArgv(readGoldenFile(t, dir, "cmd"), absolutePath(t, dir)),
		stdout:   []byte(readGoldenFile(t, dir, "stdout")),
		stderr:   []byte(readGoldenFile(t, dir, "stderr")),
		exitCode: exitCode,
	}
}

func goldenArgv(command, dir string) []string {
	argv := []string{"vobject"}
	for _, argument := range strings.Fields(command) {
		if argument == inputPlaceholder {
			argument = filepath.Join(dir, "input")
		}

		argv = append(argv, strings.ReplaceAll(argument, directoryPlaceholder, dir))
	}

	return argv
}

func absolutePath(t *testing.T, dir string) string {
	t.Helper()

	absolute, err := filepath.Abs(dir)
	if err != nil {
		t.Fatalf("%s: %v", dir, err)
	}

	return absolute
}

func readGoldenFile(t *testing.T, dir, name string) string {
	t.Helper()

	content, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}

	return string(content)
}
