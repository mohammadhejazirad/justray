package cli

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/luynrs/justray/internal/domain"
	"github.com/luynrs/justray/internal/ipc"
)

var upCmd = &cobra.Command{
	Use:     "up [id | name]",
	Short:   "Connect",
	GroupID: cmdGroup,
	Args:    cobra.MaximumNArgs(1),
}

func (a *app) up(cmd *cobra.Command, args []string) error {
	mode, err := requestedMode(cmd)
	if err != nil {
		return err
	}
	asRegex, _ := cmd.Flags().GetBool("regex")
	if asRegex && len(args) == 0 {
		return errors.New("missing regex pattern")
	}
	ctx := cmd.Context()

	snapshot, err := a.client.Snapshot(ctx)
	if err != nil {
		return err
	}
	a.style(snapshot.Settings)
	nodes := snapshot.Nodes
	var key string
	if len(args) > 0 {
		key = args[0]
	} else {
		if snapshot.Status.Connected {
			if mode != nil {
				snapshot, err = a.run(ctx, "Switching to "+strings.ToUpper(mode.Label()), func() error {
					return a.client.SetMode(ctx, *mode)
				}, snapshot.Status.NodeRef, mode)
				if err != nil {
					return err
				}
			}
			a.report(snapshot)
			return nil
		}
		if snapshot.Selected.NodeID == "" {
			return errors.New("no node selected")
		}
		key = snapshot.Selected.NodeID
		if snapshot.Selected.SubscriptionID != "" {
			nodes = slices.DeleteFunc(nodes, func(node ipc.Node) bool { return node.SubscriptionID != snapshot.Selected.SubscriptionID })
		}
	}
	node, err := match(a.terminal, key, "node", nodes, func(node ipc.Node) (string, string) { return node.NodeID, node.Name }, asRegex)
	if err != nil {
		return err
	}
	snapshot, err = a.run(ctx, "Connecting to "+a.clean(node.Name), func() error {
		return a.client.Connect(ctx, node.Ref(), mode)
	}, node.Ref(), mode)
	if err != nil {
		return err
	}
	a.report(snapshot)
	return nil
}

func requestedMode(cmd *cobra.Command) (*domain.ConnectionMode, error) {
	var mode *domain.ConnectionMode
	for _, candidate := range []domain.ConnectionMode{domain.ModeProxy, domain.ModeSystemProxy, domain.ModeTUN} {
		if enabled, _ := cmd.Flags().GetBool(string(candidate)); enabled {
			if mode != nil {
				return nil, errors.New("choose only one of --proxy, --system-proxy or --tun")
			}
			mode = &candidate
		}
	}
	return mode, nil
}

func init() {
	upCmd.Flags().Bool("tun", false, "Connect in TUN mode")
	upCmd.Flags().Bool("proxy", false, "Start a local proxy")
	upCmd.Flags().Bool("system-proxy", false, "Set the operating system proxy while connected")
	upCmd.Flags().BoolP("regex", "r", false, "Match node name by regular expression")
}

func (a *app) run(ctx context.Context, text string, op func() error, ref domain.NodeRef, want *domain.ConnectionMode) (ipc.Snapshot, error) {
	stop := a.spin(text)
	err := op()
	stop()
	if err == nil {
		snapshot, err := a.client.Snapshot(ctx)
		st := snapshot.Status
		if err == nil && (!st.Connected || st.NodeRef != ref || want != nil && st.Mode != *want) {
			return snapshot, errors.New("requested connection is not active")
		}
		return snapshot, err
	}
	if !errors.Is(err, ipc.ErrElevate) {
		return ipc.Snapshot{}, err
	}
	stop = a.spin("Granting permissions")
	defer stop()
	if want == nil {
		want = new(domain.ModeTUN)
	}
	return a.client.AwaitConnection(ctx, ref, want)
}

func (a *app) report(snapshot ipc.Snapshot) {
	a.headline(snapshot.Status)
	a.details(snapshot.Status, snapshot.Nodes)
}
