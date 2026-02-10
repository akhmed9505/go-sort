//go:build integration

package integration

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const binName = "gosort"

func buildBinary(t *testing.T) string {
	t.Helper()
	binPath := filepath.Join(t.TempDir(), binName)
	cmd := exec.Command("go", "build", "-o", binPath, "go-sort/cmd/sort")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("failed to build binary: %v\n%s", err, out)
	}
	return binPath
}

func runCmd(t *testing.T, bin string, args ...string) string {
	t.Helper()
	cmd := exec.Command(bin, args...)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		t.Fatalf("command failed: %v\nOutput:\n%s", err, out.String())
	}
	return strings.TrimRight(out.String(), "\n")
}

func TestSort_Numeric(t *testing.T) {
	bin := buildBinary(t)
	out := runCmd(t, bin, "-n", "../testdata/nums.txt")
	expected := "1\n2\n10\n20"
	if out != expected {
		t.Errorf("unexpected output:\nGot:\n%s\nWant:\n%s", out, expected)
	}
}

func TestSort_ByColumn(t *testing.T) {
	bin := buildBinary(t)
	out := runCmd(t, bin, "-k", "2", "-t", "\t", "../testdata/table.txt")
	expected := "2\ta\n1\tb\n3\tc"
	if out != expected {
		t.Errorf("unexpected output:\nGot:\n%s\nWant:\n%s", out, expected)
	}
}

func TestSort_CheckWithColumn(t *testing.T) {
	bin := buildBinary(t)
	// sorted by 2nd column: 1 < 2
	// not sorted by 1st column: B > A
	content := "B\t1\nA\t2"
	tmpFile := filepath.Join(t.TempDir(), "check_col.txt")
	if err := os.WriteFile(tmpFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	// Check by column 2 (should pass)
	cmdPass := exec.Command(bin, "-c", "-k", "2", "-t", "\t", tmpFile)
	if err := cmdPass.Run(); err != nil {
		t.Errorf("expected check to pass for column 2, got error: %v", err)
	}

	// Check by column 1 (should fail)
	cmdFail := exec.Command(bin, "-c", "-k", "1", "-t", "\t", tmpFile)
	if err := cmdFail.Run(); err == nil {
		t.Error("expected check to fail for column 1, but it passed")
	}
}

func TestSort_HumanNumeric(t *testing.T) {
	bin := buildBinary(t)
	out := runCmd(t, bin, "-h", "../testdata/sizes.txt")
	expected := "10K\n500K\n10M\n200M\n1G\n1.5G\n5G"
	if out != expected {
		t.Errorf("unexpected output:\nGot:\n%s\nWant:\n%s", out, expected)
	}
}

func TestSort_Months(t *testing.T) {
	bin := buildBinary(t)
	out := runCmd(t, bin, "-M", "../testdata/months.txt")
	// Expected chronological order: Jan, Jan, Feb, Mar, May, Aug, Sep, Dec
	expected := "Jan\nJan\nFeb\nMar\nMay\nAug\nSep\nDec"
	if out != expected {
		t.Errorf("unexpected output:\nGot:\n%s\nWant:\n%s", out, expected)
	}
}

func TestSort_Unique(t *testing.T) {
	bin := buildBinary(t)
	out := runCmd(t, bin, "-u", "../testdata/duplicates.txt")
	expected := "apple\nbanana\ncherry\ndate"
	if out != expected {
		t.Errorf("unexpected output:\nGot:\n%s\nWant:\n%s", out, expected)
	}
}

func TestSort_Reverse(t *testing.T) {
	bin := buildBinary(t)
	out := runCmd(t, bin, "-n", "-r", "../testdata/nums.txt")
	expected := "20\n10\n2\n1"
	if out != expected {
		t.Errorf("unexpected output:\nGot:\n%s\nWant:\n%s", out, expected)
	}
}

func TestSort_Big(t *testing.T) {
	bin := buildBinary(t)
	out := runCmd(t, bin, "-n", "../testdata/big.txt")

	// Проверяем, что первая и последняя строки верны
	lines := strings.Split(out, "\n")
	if len(lines) != 1000 {
		t.Fatalf("expected 1000 lines, got %d", len(lines))
	}
	if lines[0] != "1" || lines[999] != "1000" {
		t.Errorf("unexpected range: first=%s, last=%s", lines[0], lines[999])
	}
}
