package sandbox

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEnsureExecWorkdirCreatesDirUnderTaskWorkspace(t *testing.T) {
	root := t.TempDir()
	b := &DockerBackend{cfg: DockerConfig{WorkspaceRoot: root}}

	if err := b.ensureExecWorkdir("17", "/workspace/i54"); err != nil {
		t.Fatalf("ensureExecWorkdir: %v", err)
	}
	fi, err := os.Stat(filepath.Join(root, "17", "i54"))
	if err != nil || !fi.IsDir() {
		t.Fatalf("workdir not created under task workspace: %v", err)
	}
}

func TestEnsureExecWorkdirIgnoresNonWorkspacePaths(t *testing.T) {
	root := t.TempDir()
	b := &DockerBackend{cfg: DockerConfig{WorkspaceRoot: root}}

	for _, wd := range []string{"", "/workspace", "/tmp/x"} {
		if err := b.ensureExecWorkdir("17", wd); err != nil {
			t.Fatalf("workdir %q: unexpected error %v", wd, err)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "17")); !os.IsNotExist(err) {
		t.Fatalf("non-workspace workdirs must not create anything, stat err=%v", err)
	}
}

func TestEnsureExecWorkdirRefusesEscape(t *testing.T) {
	root := t.TempDir()
	b := &DockerBackend{cfg: DockerConfig{WorkspaceRoot: root}}

	for _, wd := range []string{"/workspace/../../etc", "/workspace/../17x"} {
		if err := b.ensureExecWorkdir("17", wd); err == nil {
			t.Fatalf("workdir %q: expected refusal, got nil", wd)
		}
	}
}
