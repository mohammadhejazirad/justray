package tui

import (
	"cmp"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/luynrs/justray/internal/client/tui/style"
	"github.com/luynrs/justray/internal/client/tui/tree"
	"github.com/luynrs/justray/internal/domain"
)

var connectionModes = [...]domain.ConnectionMode{domain.ModeProxy, domain.ModeSystemProxy, domain.ModeTUN}

func adjacentMode(current domain.ConnectionMode, step int) domain.ConnectionMode {
	for i, mode := range connectionModes {
		if mode == current {
			return connectionModes[(i+step+len(connectionModes))%len(connectionModes)]
		}
	}
	return domain.ModeProxy
}

func modeLabels(width int) ([len(connectionModes)]string, int) {
	var labels [len(connectionModes)]string
	total := 0
	for i, mode := range connectionModes {
		labels[i] = mode.Label()
		total += style.SegmentWidth(labels[i])
	}
	if width < total {
		total -= lipgloss.Width(labels[1]) - lipgloss.Width("System")
		labels[1] = "System"
	} else if width >= lipgloss.Width(style.Title())+2+total+2*len(labels) {
		for i, label := range labels {
			labels[i] = " " + label + " "
			total += 2
		}
	}
	return labels, total
}

func modeAt(x, w int) (domain.ConnectionMode, bool) {
	labels, total := modeLabels(w)
	start := w - total
	if start < 0 || x < start || x >= w {
		return "", false
	}
	for i, label := range labels {
		start += style.SegmentWidth(label)
		if x < start {
			return connectionModes[i], true
		}
	}
	return "", false
}

func (m *Model) View() tea.View {
	v := tea.NewView(m.content())
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	v.ReportFocus = true
	v.WindowTitle = "JustRay"
	return v
}

func (m *Model) content() string {
	if m.quitting || m.w <= 0 || m.h <= 0 {
		return ""
	}

	content := m.title()
	if m.hasBody() {
		var body string
		if m.dialog != nil {
			body = m.dialog.View()
		} else {
			body = m.tree()
		}
		rule := style.Gray.Render(strings.Repeat(m.terminal.Rule(), m.w))
		content = style.Fit(content+"\n\n"+body, m.h-footerLines) + "\n" + rule + "\n" + m.footer() + "\n"
		err := m.err
		if m.dialog != nil {
			err = cmp.Or(m.dialog.Err(), err)
		}
		if m.dialog == nil && (m.filter.Focused() || m.filter.Value() != "" && err == "") {
			content += style.Clip(m.filter.View(), m.w)
		} else if err != "" {
			errStyle := style.Red
			if strings.HasPrefix(err, "Warning:") {
				errStyle = style.Yellow
			}
			content += style.Clip(errStyle.Bold(true).Italic(true).Render(m.terminal.Sanitize(err, true)), m.w)
		}
	}
	if m.activeModal != modalNone {
		return m.modal(content)
	}
	return content
}

func (m *Model) title() string {
	left := style.Title()
	if m.dialog != nil {
		return style.Clip(style.Flush(left, m.dialog.TabBar(), m.w), m.w)
	}
	labels, modeWidth := modeLabels(m.w)
	room := m.w - modeWidth
	active := cmp.Or(m.snapshot.Status.Mode, domain.ModeProxy)
	if room < 0 {
		return style.Clip(m.terminal.Segment(active.Label(), true), m.w)
	}
	var right string
	for i, label := range labels {
		right += m.terminal.Segment(label, active == connectionModes[i])
	}
	if room < lipgloss.Width(style.Brand())+2 {
		return strings.Repeat(" ", room) + right
	}
	if room < lipgloss.Width(left)+2 {
		left = style.Brand()
	}
	total := len(m.snapshot.Nodes)
	count := fmt.Sprintf("%d nodes", total)
	if total == 1 {
		count = "1 node"
	}
	if strings.TrimSpace(m.filter.Value()) != "" {
		count = fmt.Sprintf("%d/%d matched", m.list.Matches, total)
	}
	summary := "  " + m.terminal.Sep() + "  " + count
	if m.live && lipgloss.Width(left+summary)+2 <= room {
		left += style.Gray.Render(summary)
	}
	return style.Flush(left, right, m.w)
}

func (m *Model) tree() string {
	data := m.data()
	h := m.height()
	rows := m.list.Rows

	lines := make([]string, 0, h)

	switch {
	case len(rows) > 0:
		cursor := m.list.Position(m.cursor)
		for i, r := range rows[m.scroll:min(m.scroll+h, len(rows))] {
			pos := m.scroll + i
			selected := pos == cursor || (r.Kind == tree.Meta && cursor >= 0 && pos == cursor+1 && rows[cursor].Kind == tree.Header)
			lines = append(lines, style.Clip(data.Render(r, selected, m.w), m.w))
		}
	case m.filter.Value() != "":
		lines = append(lines, style.Clip("  No matching nodes    "+style.KeyHint("esc", "clear filter"), m.w))
	default:
		lines = append(lines, style.Clip("  "+style.Bold.Render("No subscriptions yet"), m.w),
			style.Clip("  "+style.KeyHint("a", "Add a subscription or node link"), m.w))
	}

	return strings.Join(lines, "\n")
}

func (m *Model) footer() string {
	hint := m.footerHint()
	hintWidth := lipgloss.Width(hint)
	width := max(m.w-hintWidth-2, 0)
	status := ansi.Truncate(m.statusLine(width), width, strings.Repeat(".", min(3, width)))
	return style.Pad(status, max(m.w-hintWidth, 0)) + hint
}

func (m *Model) statusLine(width int) string {
	sep := style.Gray.Render(" " + m.terminal.Sep() + " ")
	progress := style.Yellow.Render(m.spin.View()) + " "
	switch {
	case m.starting:
		return progress + "Starting daemon"
	case m.pending != "":
		return progress + m.pending
	case !m.live:
		return style.Yellow.Render(m.terminal.Dot(false) + " Daemon offline")
	case m.snapshot.Status.Busy:
		return progress + "Updating"
	case m.connected():
		st := m.snapshot.Status
		prefix := style.Green.Render(m.terminal.Dot(true)) + " "
		if m.importing > 0 {
			prefix = progress + "Importing" + sep
		} else if width >= 32 {
			prefix += style.Green.Bold(true).Render("Connected") + sep
		}
		name := m.terminal.Sanitize(st.NodeName, m.emoji())
		suffix := sep + style.Uptime(st.Uptime())
		if st.Mode != domain.ModeTUN && st.Port > 0 {
			port := sep + style.Gray.Render(fmt.Sprintf("port %d", st.Port))
			if lipgloss.Width(prefix+name+suffix+port) <= width {
				suffix += port
			}
		}
		if space := width - lipgloss.Width(prefix+suffix); space >= 8 {
			return prefix + ansi.Truncate(name, space, "...") + suffix
		}
		return prefix + name
	case m.importing > 0:
		return progress + "Importing"
	default:
		label := style.Gray.Render(m.terminal.Dot(false) + " Disconnected")
		if m.last != nil && width >= 28 {
			label += sep + style.Gray.Render("Last ") + m.terminal.Sanitize(m.last.Name, m.emoji())
		}
		return label
	}
}

func (m *Model) footerHint() string {
	switch {
	case m.activeModal != modalNone:
		return m.terminal.KeyHints(m.w, [2]string{"esc", "cancel"})
	case m.editing():
		return m.terminal.KeyHints(m.w, [2]string{m.terminal.Enter(), "apply"}, [2]string{"esc", "cancel"})
	case m.dialog != nil && m.dialog.Changed():
		return m.terminal.KeyHints(m.w, [2]string{"esc", "save"}, [2]string{"q", "discard"}, [2]string{"?", "shortcuts"})
	case m.dialog != nil || !m.live || m.changingConnection():
		return m.helpHint()
	}
	width := max(m.w/2, m.w-44, 1)
	help := [2]string{"?", "shortcuts"}
	if m.connected() {
		return m.terminal.KeyHints(width, [2]string{disconnectKey, "disconnect"}, [2]string{"f", "locate"}, help)
	}
	primary := [2]string{"a", "add"}
	if row, ok := m.list.At(m.cursor); ok && row.Kind == tree.Node {
		primary = [2]string{m.terminal.Enter(), "connect"}
	} else if m.filter.Value() != "" {
		primary = [2]string{"esc", "clear filter"}
	}
	if m.last != nil {
		return m.terminal.KeyHints(width, [2]string{"c", "reconnect"}, primary, help)
	}
	return m.terminal.KeyHints(width, primary, [2]string{"/", "filter"}, help)
}

func (m *Model) helpHint() string {
	return m.terminal.KeyHints(max(m.w-4, 1), [2]string{"?", "shortcuts"})
}
