//go:build !windows

package shell

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"nomo/desktop/internal/config"
	"nomo/desktop/internal/i18n"
)

// TestCrashKeepsUnsavedTabs: um processo edita abas não salvas e é morto com SIGKILL (como uma pane: sem fechar
// janela nem sair); ao reabrir, o texto, o título e a cor das abas voltam do SQLite.
func TestCrashKeepsUnsavedTabs(t *testing.T) {
	if dir := os.Getenv("NOMO_CRASH_DIR"); dir != "" {
		crashChild(dir)
		return
	}
	dir := t.TempDir()
	cmd := exec.Command(os.Args[0], "-test.run=^TestCrashKeepsUnsavedTabs$")
	cmd.Env = append(os.Environ(), "NOMO_CRASH_DIR="+dir)
	err := cmd.Run()
	if ee, ok := err.(*exec.ExitError); !ok || ee.Sys().(syscall.WaitStatus).Signal() != syscall.SIGKILL {
		t.Fatalf("o filho deveria morrer por SIGKILL: %v", err)
	}
	cfg, _ := config.Load(filepath.Join(dir, config.FileName))
	r := New(Options{Config: cfg, Locale: i18n.PtBR, Primary: true})
	if len(r.tabs) != 1 || r.tabs[0].text() != "texto que não pode sumir\n" || r.tabs[0].Title != "Importante" || r.tabs[0].Color != 2 {
		t.Fatalf("abas após a pane: %d", len(r.tabs))
	}
}

// crashChild edita como o app faz (gravação em segundo plano do trackWorkspace) e morre sem fechar nada.
func crashChild(dir string) {
	cfg, _ := config.Load(filepath.Join(dir, config.FileName))
	s := New(Options{Config: cfg, Locale: i18n.PtBR, Primary: true})
	s.NewDocument()
	s.activeTab().Ed.SetSource("texto que não pode sumir\n")
	s.applyTabRename(s.activeTab().ID, "Importante")
	s.activeTab().Color = 2
	s.persistWorkspace(true)
	// Espera a gravação em segundo plano terminar (o app grava ~1 s após a última edição).
	for i := 0; i < 100; i++ {
		workspaceWrites.Lock()
		ws, _, saved, _ := loadWorkspaceDB(dir)
		workspaceWrites.Unlock()
		if saved && len(ws) == 1 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	_ = syscall.Kill(os.Getpid(), syscall.SIGKILL)
	select {}
}
