package core

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/sagernet/sing-box/log"

	"github.com/luynrs/justray/internal/daemon/store"
	"github.com/luynrs/justray/internal/domain"
	"github.com/luynrs/justray/internal/ipc"
)

func (c *Core) Restore() error {
	return c.change(c.ctx, false, func(ctx context.Context) error {
		state := c.current()
		var restoreErr error
		if pending := state.Pending; pending != nil {
			ref, err := c.restoreSaved(ctx, state, pending.Ref, pending.Tun)
			if errors.Is(err, ipc.ErrElevate) {
				return err
			}
			restoreErr = err
			if err == nil && ref.NodeID != "" {
				state.Active, state.Last, state.Tun = ref, ref, pending.Tun
			}
			state.Pending = nil
			state.Collapsed = c.current().Collapsed
			if err := c.commit(state); err != nil {
				return err
			}
		}
		if state.Settings.Autostart == "on" && !c.conn.Status().Connected {
			_, err := c.restoreSaved(ctx, state, state.Active, state.Tun)
			if errors.Is(err, ipc.ErrElevate) {
				return err
			}
			restoreErr = errors.Join(restoreErr, err)
		}
		if restoreErr != nil {
			c.conn.SetError(restoreErr)
		}
		return nil
	})
}

func (c *Core) RestoreFailed(err error) {
	_ = c.change(c.ctx, false, func(ctx context.Context) error {
		state := c.current()
		if state.Pending != nil {
			state.Pending = nil
			err = errors.Join(err, c.commit(state))
			if !state.Tun {
				_, restoreErr := c.restoreSaved(ctx, state, state.Active, false)
				err = errors.Join(err, restoreErr)
			}
		}
		c.conn.SetError(err)
		return nil
	})
}

func (c *Core) restoreSaved(ctx context.Context, state store.State, saved domain.NodeRef, tun bool) (domain.NodeRef, error) {
	node, ref, err := find(state.Subscriptions, saved)
	if err != nil {
		if saved.NodeID != "" {
			log.Warn("cannot restore saved node ", saved.NodeID, ": ", err)
		}
		return domain.NodeRef{}, nil
	}
	return ref, c.external(func() error { return c.conn.Connect(ctx, node, ref, state.Settings, tun) })
}

func (c *Core) RestartRequested() <-chan struct{} { return c.restart }

type elevationRequest struct{ *store.Pending }

func (*elevationRequest) Error() string { return ipc.ErrElevate.Error() }
func (*elevationRequest) Unwrap() error { return ipc.ErrElevate }

func (c *Core) RequestRestart(err error) {
	request, ok := err.(*elevationRequest)
	if !ok {
		return
	}
	c.opMu.Lock()
	defer c.opMu.Unlock()
	ctx, cancel := context.WithTimeout(c.ctx, ipc.Timeout)
	defer cancel()
	for c.changing != nil {
		done := c.changing.done
		c.opMu.Unlock()
		select {
		case <-done:
		case <-ctx.Done():
			c.opMu.Lock()
			return
		}
		c.opMu.Lock()
	}
	if ctx.Err() != nil {
		return
	}
	if c.current().Pending == request.Pending {
		select {
		case c.restart <- struct{}{}:
		default:
		}
	}
}

func selectMode(next *store.State, mode domain.ConnectionMode) error {
	switch mode {
	case domain.ModeProxy:
		next.Settings.ProxyType = "local"
	case domain.ModeSystemProxy:
		next.Settings.ProxyType = "system"
	case domain.ModeTUN:
		// Keep the proxy preference intact if privilege elevation fails.
	default:
		return fmt.Errorf("unknown connection mode %q", mode)
	}
	next.Tun = mode == domain.ModeTUN
	return nil
}

func (c *Core) Connect(ctx context.Context, nodeID, subID string, mode *domain.ConnectionMode) error {
	return c.change(ctx, false, func(ctx context.Context) error {
		previous := c.current()
		before := c.conn.Status()
		if before.Connected {
			previous.Active, previous.Last, previous.Tun = before.NodeRef, before.NodeRef, before.Mode == domain.ModeTUN
		}
		previous.Pending = nil
		next := previous
		node, ref, err := find(next.Subscriptions, domain.NodeRef{SubscriptionID: subID, NodeID: nodeID})
		if err != nil {
			return err
		}
		next.Active, next.Last = ref, ref
		if mode != nil {
			if err := selectMode(&next, *mode); err != nil {
				return err
			}
		}
		return c.finishConnection(ctx, previous, next, before, c.external(func() error { return c.conn.Connect(ctx, node, ref, next.Settings, next.Tun) }))
	})
}

func (c *Core) Disconnect(ctx context.Context) error {
	return c.change(ctx, false, func(ctx context.Context) error {
		next := c.current()
		next.Active = domain.NodeRef{}
		next.Pending = nil
		return c.finishDisconnect(ctx, next, true)
	})
}

func (c *Core) finishDisconnect(ctx context.Context, next store.State, dropConn bool) error {
	if err := c.commit(next); err != nil {
		return err
	}
	if dropConn {
		return c.external(func() error { return c.conn.Disconnect(context.WithoutCancel(ctx)) })
	}
	return nil
}

func (c *Core) SetMode(ctx context.Context, mode domain.ConnectionMode) error {
	return c.change(ctx, false, func(ctx context.Context) error {
		previous := c.current()
		before := c.conn.Status()
		if before.Connected {
			previous.Active, previous.Last, previous.Tun = before.NodeRef, before.NodeRef, before.Mode == domain.ModeTUN
		}
		previous.Pending = nil
		next := previous
		if err := selectMode(&next, mode); err != nil {
			return err
		}
		var applyErr error
		if before.Connected && before.Mode != mode {
			node, ref, err := find(next.Subscriptions, before.NodeRef)
			if err != nil {
				return err
			}
			applyErr = c.external(func() error { return c.conn.Apply(ctx, node, ref, next.Settings, next.Tun) })
		}
		return c.finishConnection(ctx, previous, next, before, applyErr)
	})
}

func (c *Core) finishConnection(ctx context.Context, previous, next store.State, before ipc.Status, err error) error {
	previous.Collapsed = c.current().Collapsed
	next.Collapsed = previous.Collapsed
	if cancellation := ctx.Err(); cancellation != nil {
		err = cancellation
	}
	switch {
	case err == nil:
		if err = c.commitConnection(previous, next); err == nil {
			c.conn.SetError(nil)
			return nil
		}
	case errors.Is(err, ipc.ErrElevate):
		previous.Pending = &store.Pending{Ref: next.Active, Tun: next.Tun}
		if err = c.commit(previous); err == nil {
			c.conn.SetError(nil)
			return &elevationRequest{previous.Pending}
		}
	default:
		if saveErr := c.commit(previous); saveErr != nil {
			log.Error("cannot roll back state: ", saveErr)
			err = fmt.Errorf("%w; cannot roll back state: %w", err, saveErr)
		}
	}
	if restoreErr := c.restore(ctx, previous, before); restoreErr != nil {
		c.conn.SetError(restoreErr)
		return fmt.Errorf("%w; cannot restore connection: %w", err, restoreErr)
	}
	return err
}

// A mode change may update both the proxy preference and the active node.
// Roll back the preference if saving the new state fails.
func (c *Core) commitConnection(previous, next store.State) error {
	if next.Settings.ProxyType == previous.Settings.ProxyType {
		return c.commit(next)
	}
	if err := c.store.SaveConfig(next.Settings); err != nil {
		return err
	}
	if err := c.commit(next); err != nil {
		return errors.Join(err, c.store.SaveConfig(previous.Settings))
	}
	return nil
}

func (c *Core) restore(ctx context.Context, state store.State, before ipc.Status) error {
	status := c.conn.Status()
	if status.Connected == before.Connected && status.NodeRef == before.NodeRef && status.Mode == before.Mode {
		return nil
	}
	ctx = context.WithoutCancel(ctx)
	if !before.Connected {
		return c.external(func() error { return c.conn.Disconnect(ctx) })
	}
	node, ref, err := find(state.Subscriptions, before.NodeRef)
	if err != nil {
		return err
	}
	return c.external(func() error { return c.conn.Connect(ctx, node, ref, state.Settings, before.Mode == domain.ModeTUN) })
}

func find(subs []store.Subscription, target domain.NodeRef) (domain.Node, domain.NodeRef, error) {
	if target.NodeID == "" {
		return domain.Node{}, domain.NodeRef{}, errors.New("node not found")
	}
	var node domain.Node
	var ref domain.NodeRef
	for _, sub := range subs {
		if target.SubscriptionID != "" && sub.ID != target.SubscriptionID {
			continue
		}
		for _, n := range sub.Nodes {
			if !strings.HasPrefix(n.ID, target.NodeID) {
				continue
			}
			if ref.NodeID != "" && ref != (domain.NodeRef{SubscriptionID: sub.ID, NodeID: n.ID}) {
				return domain.Node{}, domain.NodeRef{}, fmt.Errorf("ambiguous node ID: %s", target.NodeID)
			}
			node, ref = n, domain.NodeRef{SubscriptionID: sub.ID, NodeID: n.ID}
		}
	}
	if ref.NodeID == "" {
		return domain.Node{}, domain.NodeRef{}, fmt.Errorf("node not found: %s", target.NodeID)
	}
	return node, ref, nil
}
