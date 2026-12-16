package tui

import (
	"errors"
	"slices"

	tea "charm.land/bubbletea/v2"

	"github.com/luynrs/justray/internal/client/tui/tree"
	"github.com/luynrs/justray/internal/domain"
	"github.com/luynrs/justray/internal/ipc"
)

func (m *Model) activate(r tree.Row) tea.Cmd {
	if r.Kind == tree.Header {
		return action(false, nil, func() error { return m.client.SetCollapsed(m.watch, r.Sub.SubscriptionID, nil) })
	}
	return m.connect(r.Node.Ref())
}

func (m *Model) connectionAction(label string, start, fn func() error) tea.Cmd {
	if m.changingConnection() {
		return nil
	}
	m.err = ""
	m.pending = label
	return action(true, start, fn)
}

func (m *Model) connect(ref domain.NodeRef) tea.Cmd {
	if m.connected() && m.snapshot.Status.NodeRef == ref {
		return nil
	}
	return m.connectionAction("Connecting", m.start, func() error {
		return m.await(m.client.Connect(m.watch, ref, nil), ref, domain.ModeTUN)
	})
}

func (m *Model) disconnect() tea.Cmd {
	if !m.connected() {
		return nil
	}
	return m.connectionAction("Disconnecting", nil, func() error {
		return m.client.Disconnect(m.watch)
	})
}

func (m *Model) fold(collapsed bool) tea.Cmd {
	row, ok := m.list.At(m.cursor)
	if !ok {
		return nil
	}
	if collapsed && row.Kind == tree.Node {
		for m.list.Rows[m.list.Selectable[m.cursor]].Kind == tree.Node {
			m.cursor--
		}
		m.cursor, m.scroll = m.list.Reveal(m.cursor, m.scroll, m.height())
	}
	return action(false, nil, func() error { return m.client.SetCollapsed(m.watch, row.Sub.SubscriptionID, &collapsed) })
}

func (m *Model) probe() tea.Cmd {
	row, ok := m.list.At(m.cursor)
	if !ok {
		return nil
	}
	if row.Node == nil {
		return action(false, m.start, func() error {
			return m.client.Probe(m.watch, row.Sub.SubscriptionID, "")
		})
	}
	if m.live && row.Node.Probing {
		return nil
	}
	m.err = ""
	ref := row.Node.Ref()
	return action(false, nil, func() error {
		if err := request(m.start, func() error {
			return m.client.Probe(m.watch, ref.SubscriptionID, ref.NodeID)
		}); err != nil {
			return err
		}
		snapshot, err := m.client.Snapshot(m.watch)
		if err != nil {
			return err
		}
		for _, node := range snapshot.Nodes {
			if node.Ref() == ref && node.Latency() == "failed" && node.Error != "" {
				return errors.New(node.Error)
			}
		}
		return nil
	})
}

func (m *Model) refresh() tea.Cmd {
	row, ok := m.list.At(m.cursor)
	if !ok || !row.Sub.Refreshable {
		return nil
	}
	return action(false, m.start, func() error { return m.client.RefreshSubscriptions(m.watch, row.Sub.SubscriptionID) })
}

func (m *Model) reorder(dir int) tea.Cmd {
	r, ok := m.list.At(m.cursor)
	if !ok || r.Kind != tree.Header {
		return nil
	}
	id := r.Sub.SubscriptionID
	i := slices.IndexFunc(m.snapshot.Subscriptions, func(sub ipc.Subscription) bool { return sub.SubscriptionID == id })
	j := i + dir
	if i < 0 || j < 0 || j >= len(m.snapshot.Subscriptions) {
		return nil
	}
	return action(false, m.start, func() error { return m.client.MoveSubscription(m.watch, id, dir) })
}

func (m *Model) setMode(mode domain.ConnectionMode) tea.Cmd {
	if !m.live || mode == m.snapshot.Status.Mode {
		return nil
	}
	ref := m.snapshot.Status.NodeRef
	return m.connectionAction("Switching mode", m.start, func() error {
		return m.await(m.client.SetMode(m.watch, mode), ref, mode)
	})
}

func (m *Model) await(err error, ref domain.NodeRef, mode domain.ConnectionMode) error {
	if errors.Is(err, ipc.ErrElevate) {
		_, err = m.client.AwaitConnection(m.watch, ref, &mode)
	}
	return err
}
