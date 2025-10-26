package gocat

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func captureOutput(f func()) string {
	var buf bytes.Buffer
	stdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	done := make(chan bool)
	go func() {
		io.Copy(&buf, r)
		done <- true
	}()

	f()
	w.Close()
	os.Stdout = stdout
	<-done

	return buf.String()
}

func TestCatCommand(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "cat_test_*.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())

	content := "Hello\nWorld\n"
	tmpFile.WriteString(content)
	tmpFile.Close()

	out := captureOutput(func() {
		CatCommand([]string{tmpFile.Name()})
	})

	if out != content {
		t.Errorf("expected %q, got %q", content, out)
	}
}

func TestLsCommand(t *testing.T) {
	tmpDir := t.TempDir()
	os.WriteFile(filepath.Join(tmpDir, "a.txt"), []byte("one"), 0644)
	os.WriteFile(filepath.Join(tmpDir, "b.txt"), []byte("two"), 0644)
	os.Mkdir(filepath.Join(tmpDir, "subdir"), 0755)

	out := captureOutput(func() {
		LsCommand([]string{tmpDir})
	})

	if !strings.Contains(out, "a.txt") || !strings.Contains(out, "b.txt") {
		t.Errorf("ls output missing files: %q", out)
	}
	if !strings.Contains(out, "subdir/") {
		t.Errorf("ls output missing subdir: %q", out)
	}
}

func TestHeadCommand(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "head_test_*.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())

	content := "1\n2\n3\n4\n5\n"
	tmpFile.WriteString(content)
	tmpFile.Close()

	out := captureOutput(func() {
		HeadCommand([]string{"-n", "3", tmpFile.Name()})
	})

	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 3 || lines[0] != "1" || lines[2] != "3" {
		t.Errorf("unexpected head output: %q", out)
	}
}

func TestTailCommand(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "tail_test_*.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())

	content := "1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n"
	tmpFile.WriteString(content)
	tmpFile.Close()

	out := captureOutput(func() {
		TailCommand([]string{"-n", "3", tmpFile.Name()})
	})

	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 3 || lines[0] != "8" || lines[2] != "10" {
		t.Errorf("unexpected tail output: %q", out)
	}
}
