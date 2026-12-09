package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"opsdrop/internal/client"
)

// Exercise the dependency integration without a terminal or HTTP requests.
// Commands returned by Update are deliberately not executed.
func TestDependencyNavigationAndRendering(t *testing.T) {
	t.Setenv("SERVER_URL", "")
	m := New(client.New(&client.Config{RemoteURL: "http://127.0.0.1:1", LastLoginUser: "compat-user"}))
	update := func(msg tea.Msg) {
		t.Helper()
		next, _ := m.Update(msg)
		m = next.(Model)
	}
	contains := func(want string) {
		t.Helper()
		if got := ansi.Strip(m.View()); !strings.Contains(got, want) {
			t.Fatalf("view missing %q: %q", want, got)
		}
	}
	update(tea.WindowSizeMsg{Width: 120, Height: 35})
	contains("Files")
	contains("Clipboard")
	contains("compat-user")
	update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	if !m.showHelp {
		t.Fatal("help did not open")
	}
	contains("help")
	update(tea.KeyMsg{Type: tea.KeyEsc})
	update(tea.KeyMsg{Type: tea.KeyTab})
	if m.activeView != viewClipboard || m.showHelp {
		t.Fatal("tab/escape navigation failed")
	}
	update(tea.KeyMsg{Type: tea.KeyTab})
	update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'u'}})
	if !m.showUpload {
		t.Fatal("upload overlay did not open")
	}
	contains("Upload")
	update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.showUpload {
		t.Fatal("upload overlay did not close")
	}
	update(statusMsg{text: "Grüße 👋", isErr: false})
	contains("Grüße 👋")
	update(tea.WindowSizeMsg{Width: 30, Height: 12})
	contains("Files")
	update(tea.KeyMsg{Type: tea.KeyCtrlC})
	if !m.quitting || m.View() != "" {
		t.Fatal("quit did not clear view")
	}
}
