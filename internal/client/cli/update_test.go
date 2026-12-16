package cli

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestUpdate(t *testing.T) {
	const newer = `{"tag_name":"v1.10.0"}`
	for _, tt := range []struct {
		name, response                string
		check, wantInstall, wantError bool
	}{
		{"upgrade", newer, false, true, false},
		{"check only", newer, true, false, false},
		{"same version", `{"tag_name":"v1.9.7"}`, false, false, false},
		{"no downgrade", `{"tag_name":"v1.8.9"}`, false, false, false},
		{"pre-release", `{"tag_name":"v1.10.0","prerelease":true}`, false, false, true},
		{"draft", `{"tag_name":"v1.10.0","draft":true}`, false, false, true},
		{"unexpected tag", `{"tag_name":"v1.10.0/invalid"}`, false, false, true},
		{"invalid JSON", `{`, false, false, true},
		{"HTTP failure", "", false, false, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				if tt.response == "" {
					w.WriteHeader(http.StatusForbidden)
				}
				_, _ = io.WriteString(w, tt.response)
			}))
			defer server.Close()
			var output bytes.Buffer
			var installed string
			err := update(t.Context(), &output, server.URL, "v1.9.7", tt.check, func(_ context.Context, tag string) error {
				installed = tag
				return nil
			})
			if (err != nil) != tt.wantError || (installed != "") != tt.wantInstall || installed != "" && installed != "v1.10.0" {
				t.Fatalf("installed %q, err %v, output %q", installed, err, output.String())
			}
			if tt.check && !strings.Contains(output.String(), "v1.10.0") {
				t.Errorf("missing latest version in %q", output.String())
			}
		})
	}
}

func TestUpdateInstallerFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"tag_name":"v1.10.1"}`)
	}))
	defer server.Close()
	failure := errors.New("installer failed")
	err := update(t.Context(), io.Discard, server.URL, "v1.10.0", false, func(context.Context, string) error { return failure })
	if !errors.Is(err, failure) {
		t.Fatalf("got %v, want installer failure", err)
	}
}
