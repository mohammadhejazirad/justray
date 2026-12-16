package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/mod/semver"

	"github.com/luynrs/justray"
	"github.com/luynrs/justray/internal/version"
)

const latestReleaseURL = "https://api.github.com/repos/mohammadhejazirad/justray/releases/latest"

var updateCmd = &cobra.Command{
	Use:     "update",
	Short:   "Check for or install the latest release from mohammadhejazirad/justray",
	GroupID: cmdGroup,
	Args:    cobra.NoArgs,
	RunE: func(cmd *cobra.Command, _ []string) error {
		check, _ := cmd.Flags().GetBool("check")
		return update(cmd.Context(), cmd.OutOrStdout(), latestReleaseURL, version.String(), check, installRelease)
	},
}

func init() {
	updateCmd.Flags().Bool("check", false, "Show installed and latest versions without installing")
}

var releaseTag = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+$`)

func update(ctx context.Context, out io.Writer, url, current string, check bool, install func(context.Context, string) error) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("check GitHub releases: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("check GitHub releases: %s", resp.Status)
	}
	var release struct {
		Tag        string `json:"tag_name"`
		Prerelease bool   `json:"prerelease"`
		Draft      bool   `json:"draft"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&release); err != nil {
		return fmt.Errorf("read GitHub release: %w", err)
	}
	if release.Draft || release.Prerelease || !releaseTag.MatchString(release.Tag) || !semver.IsValid(release.Tag) || !semver.IsValid(current) {
		return fmt.Errorf("invalid release version (installed %q, latest %q)", current, release.Tag)
	}
	_, _ = fmt.Fprintf(out, "Installed %s  ·  Latest %s\n", current, release.Tag)
	if semver.Compare(release.Tag, current) <= 0 {
		_, _ = fmt.Fprintln(out, "JustRay is up to date.")
		return nil
	}
	if check {
		_, _ = fmt.Fprintln(out, "Run justray update to install this release.")
		return nil
	}
	return install(ctx, release.Tag)
}

func installRelease(ctx context.Context, tag string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	exe, err = filepath.EvalSymlinks(exe)
	if err != nil {
		return err
	}
	dir := filepath.Dir(exe)
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command",
			"& ([scriptblock]::Create([Console]::In.ReadToEnd()))")
		cmd.Stdin = strings.NewReader(justray.PowerShellInstaller)
	} else {
		cmd = exec.CommandContext(ctx, "sh", "-s")
		cmd.Stdin = strings.NewReader(justray.ShellInstaller)
	}
	cmd.Env = append(os.Environ(), "JUSTRAY_DIRECTORY="+dir, "JUSTRAY_VERSION="+tag)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("update in %s failed: %w", dir, err)
	}
	return nil
}
