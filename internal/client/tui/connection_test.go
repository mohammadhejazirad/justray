package tui

import (
	"encoding/json"
	"errors"
	"net"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/luynrs/justray/internal/client/tui/style"
	"github.com/luynrs/justray/internal/domain"
	"github.com/luynrs/justray/internal/ipc"
	"github.com/luynrs/justray/internal/version"
)

func testModel(t *testing.T, connected bool) *Model {
	t.Helper()
	m := New(nil, nil)
	t.Cleanup(m.stop)
	m.Update(tea.WindowSizeMsg{Width: 96, Height: 12})
	s := ipc.Snapshot{
		Subscriptions: []ipc.Subscription{{SubscriptionID: "default", Name: "Default", NodeCount: 2}},
		Nodes: []ipc.Node{
			{SubscriptionID: "default", NodeID: "a", Name: "North"},
			{SubscriptionID: "default", NodeID: "b", Name: "South"},
		},
	}
	s.Settings.Port = domain.DefaultPort
	s.Status.Mode = domain.ModeProxy
	s.Selected = s.Nodes[0].Ref()
	if connected {
		s.Status = ipc.Status{Connected: true, Mode: domain.ModeProxy, NodeRef: s.Selected, NodeName: s.Nodes[0].Name, Port: s.Settings.Port}
	}
	m.updateSnapshot(pushed{live: true, snapshot: s})
	return m
}

func keyPress(code rune) tea.KeyPressMsg {
	key := tea.KeyPressMsg{Code: code}
	if code >= ' ' && code <= '~' {
		key.Text = string(code)
	}
	return key
}

// Exercise the real IPC client against a single-request local socket.
func sendKey(t *testing.T, m *Model, code rune) ipc.Request {
	t.Helper()
	socket := filepath.Join(t.TempDir(), "test.sock")
	listener, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()
	m.client = ipc.New(socket)
	cmd := m.updateInput(keyPress(code))
	if cmd == nil {
		t.Fatal("expected a command")
	}
	if m.pending == "" || m.updateInput(keyPress('x')) != nil || m.connect(m.snapshot.Nodes[1].Ref()) != nil {
		t.Fatal("a second connection command was allowed while busy")
	}

	requests := make(chan ipc.Request, 1)
	go func() {
		defer close(requests)
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		_ = conn.SetDeadline(time.Now().Add(3 * time.Second))
		var req ipc.Request
		if err := json.NewDecoder(conn).Decode(&req); err == nil {
			requests <- req
			_ = json.NewEncoder(conn).Encode(ipc.Response{Version: version.Version, Success: true})
		}
	}()
	done, ok := cmd().(completed)
	if !ok || !done.connection || done.err != nil {
		t.Fatalf("unexpected result %+v", done)
	}
	m.Update(done)
	if m.pending != "" {
		t.Fatal("connection is still pending")
	}
	select {
	case req := <-requests:
		return req
	default:
		t.Fatal("command completed without sending a request")
		return ipc.Request{}
	}
}

func TestConnectionKeys(t *testing.T) {
	m := testModel(t, true)
	if m.updateInput(keyPress(tea.KeyEnter)) != nil {
		t.Fatal("Enter should leave the active node connected")
	}
	m.cursor = 2
	req := sendKey(t, m, tea.KeyEnter)
	if req.Method != "Connect" || req.Arguments.NodeID != "b" || req.Arguments.SubscriptionID != "default" {
		t.Fatalf("Enter on a different node sent %+v", req)
	}

	for _, cursor := range []int{0, 1, 2} {
		m.cursor = cursor
		if req := sendKey(t, m, 'x'); req.Method != "Disconnect" || m.cursor != cursor {
			t.Fatalf("disconnect from cursor %d sent %s and moved to %d", cursor, req.Method, m.cursor)
		}
	}
	m.filter.SetValue("hidden")
	m.refilter()
	if req := sendKey(t, m, 'x'); req.Method != "Disconnect" || m.filter.Value() != "hidden" {
		t.Fatal("disconnect must work even when the list is empty and preserve the filter")
	}

	m = testModel(t, false)
	m.cursor = 2
	if m.updateInput(keyPress('x')) != nil {
		t.Fatal("disconnect while idle should be a no-op")
	}
	if req := sendKey(t, m, 'c'); req.Method != "Connect" || req.Arguments.NodeID != "a" {
		t.Fatal("reconnect did not target the last node")
	}
	if req := sendKey(t, m, tea.KeyEnter); req.Method != "Connect" || req.Arguments.NodeID != "b" {
		t.Fatal("Enter did not target the selected node")
	}
	s := m.snapshot
	s.Selected.SubscriptionID = "removed"
	m.updateSnapshot(pushed{live: true, snapshot: s})
	if m.updateInput(keyPress('c')) != nil || strings.Contains(m.footer(), "reconnect") {
		t.Fatal("reconnect offered for a missing subscription")
	}
}

func TestDisconnectGuards(t *testing.T) {
	m := testModel(t, true)
	m.snapshot.Status.Busy = true
	if m.updateInput(keyPress('x')) != nil {
		t.Fatal("busy daemon received another request")
	}
	m.snapshot.Status.Busy = false
	for _, open := range []rune{'/', 'a', '?', 'o', 'd'} {
		m.cursor = 0
		m.updateInput(keyPress(open))
		m.updateInput(keyPress('x'))
		if m.pending != "" {
			t.Fatalf("x leaked through %q", open)
		}
		if open == '/' && m.filter.Value() != "x" || open == 'a' && m.editor.Value() != "x" {
			t.Fatalf("x was not entered as text in %q", open)
		}
		m.updateInput(keyPress(tea.KeyEsc))
	}
	m.client = ipc.New(filepath.Join(t.TempDir(), "missing.sock"))
	m.start = func() error {
		t.Fatal("disconnect restarted the daemon")
		return nil
	}
	cmd := m.updateInput(keyPress('x'))
	if cmd == nil || !strings.Contains(m.footer(), "Disconnecting") {
		t.Fatal("missing disconnect progress")
	}
	done := cmd().(completed)
	m.Update(done)
	if !errors.Is(done.err, ipc.ErrNoDaemon) || m.err == "" || m.pending != "" {
		t.Fatal("disconnect error was not surfaced")
	}
	m.updateSnapshot(pushed{})
	if m.updateInput(keyPress('x')) != nil {
		t.Fatal("offline disconnect should be a no-op")
	}
}

func TestFindActive(t *testing.T) {
	m := testModel(t, true)
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 6})
	for _, query := range []string{"north", "south", "absent"} {
		m.filter.SetValue(query)
		m.refilter()
		m.cursor, m.scroll = 0, 0
		m.updateInput(keyPress('f'))
		row, ok := m.list.At(m.cursor)
		if !ok || row.Node == nil || row.Node.Ref() != m.snapshot.Status.NodeRef || !m.visible() {
			t.Fatalf("active node not visible after filter %q", query)
		}
		if (m.filter.Value() == "") != (query != "north") {
			t.Fatalf("unexpected filter %q after finding active node", m.filter.Value())
		}
	}
}

func TestConnectionDisplay(t *testing.T) {
	m := testModel(t, true)
	if !strings.Contains(m.footer(), "port 10808") {
		t.Fatal("missing proxy port")
	}
	m.snapshot.Nodes[0].Name = strings.Repeat("東京", 30)
	m.snapshot.Status.NodeName = m.snapshot.Nodes[0].Name
	for _, tty := range []style.Terminal{false, true} {
		m.terminal = tty
		for _, width := range []int{8, 24, 40, 60, 80, 120} {
			m.Update(tea.WindowSizeMsg{Width: width, Height: 12})
			content := m.content()
			if lipgloss.Width(content) > width || lipgloss.Height(content) > m.h {
				t.Fatalf("overflow at width %d, TTY %t\n%s", width, tty, content)
			}
			if width >= 24 && (!strings.Contains(ansi.Strip(m.footer()), "x disconnect") || !strings.Contains(m.tree(), "active")) {
				t.Fatalf("missing connection state at width %d\n%s", width, content)
			}
			if width >= 24 {
				title := ansi.Strip(m.title())
				for label, want := range map[string]domain.ConnectionMode{"Proxy": domain.ModeProxy, "System": domain.ModeSystemProxy, "TUN": domain.ModeTUN} {
					left, _, found := strings.Cut(title, label)
					if mode, ok := modeAt(lipgloss.Width(left), width); !found || !ok || mode != want {
						t.Fatalf("bad mouse target for %s in %q", label, title)
					}
				}
			}
		}
	}
	m.filter.SetValue("south")
	m.refilter()
	if !strings.Contains(m.title(), "1/2 matched") {
		t.Fatal("missing match count")
	}
}

func TestModeKeys(t *testing.T) {
	for _, connected := range []bool{false, true} {
		m := testModel(t, connected)
		for _, test := range []struct {
			key  rune
			want domain.ConnectionMode
		}{
			{'m', domain.ModeSystemProxy}, {'m', domain.ModeTUN}, {'m', domain.ModeProxy},
			{'M', domain.ModeTUN}, {'M', domain.ModeSystemProxy}, {'M', domain.ModeProxy},
		} {
			req := sendKey(t, m, test.key)
			if req.Method != "SetMode" || req.Arguments.Mode == nil || *req.Arguments.Mode != test.want {
				t.Fatalf("key %c from %s sent %+v", test.key, m.snapshot.Status.Mode, req)
			}
			m.snapshot.Status.Mode = test.want
		}
	}
}

func TestProxyPortEditor(t *testing.T) {
	m := testModel(t, true)
	m.snapshot.Settings.Port = 23456
	m.updateInput(keyPress('p'))
	if m.dialog == nil || !m.dialog.Editing() || !strings.Contains(m.content(), "23456") {
		t.Fatal("proxy port editor did not open with the current port")
	}
	edit := func(value string) {
		m.updateInput(tea.KeyPressMsg{Code: 'u', Mod: tea.ModCtrl})
		for _, digit := range value {
			m.updateInput(keyPress(digit))
		}
		m.updateInput(keyPress(tea.KeyEnter))
	}
	for _, value := range []string{"0", "-1", "65536", "abc"} {
		edit(value)
		if !m.dialog.Editing() || m.dialog.Err() == "" || m.dialog.Changed() {
			t.Fatalf("invalid input %q was accepted", value)
		}
	}
	edit("65535")
	next, orig, err := m.dialog.Result()
	if err != nil || m.dialog.Editing() || next.Port != 65535 || orig.Port != 23456 {
		t.Fatalf("port change: %d -> %d, %v", orig.Port, next.Port, err)
	}
	m.updateInput(keyPress(tea.KeyEnter))
	edit("")
	next, _, err = m.dialog.Result()
	if err != nil || next.Port != 10808 {
		t.Fatalf("blank port did not reset to 10808: %d, %v", next.Port, err)
	}
	if cmd := m.updateInput(keyPress(tea.KeyEsc)); cmd == nil || !m.saving {
		t.Fatal("Esc did not save settings")
	}
}

func TestConnectionHelp(t *testing.T) {
	m := testModel(t, false)
	for _, tty := range []style.Terminal{false, true} {
		m.terminal = tty
		for _, width := range []int{40, 80} {
			m.Update(tea.WindowSizeMsg{Width: width, Height: 20})
			m.updateInput(keyPress('?'))
			help := strings.Join(strings.Fields(ansi.Strip(m.content())), " ")
			for _, hint := range []string{"x Disconnect (any row)", "m/M Next/previous mode", "p Edit proxy port"} {
				if !strings.Contains(help, hint) {
					t.Fatalf("missing %q in help at width %d, TTY %t\n%s", hint, width, tty, help)
				}
			}
			m.updateInput(keyPress('?'))
		}
	}
}
