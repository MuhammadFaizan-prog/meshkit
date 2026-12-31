package kubernetes

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const listKubeconfigA = `apiVersion: v1
kind: Config
current-context: ctx-a
clusters:
- name: cluster-a
  cluster:
    server: https://a.example.com:6443
contexts:
- name: ctx-a
  context:
    cluster: cluster-a
    user: user-a
users:
- name: user-a
  user:
    token: token-a
`

const listKubeconfigB = `apiVersion: v1
kind: Config
current-context: ctx-b
clusters:
- name: cluster-b
  cluster:
    server: https://b.example.com:6443
contexts:
- name: ctx-b
  context:
    cluster: cluster-b
    user: user-b
users:
- name: user-b
  user:
    token: token-b
`

const listKubeconfigMinimal = "apiVersion: v1\nkind: Config\n"

// KUBECONFIG may hold several files joined by filepath.ListSeparator, the way
// kubectl and client-go read it. The first file that sets a value wins and
// files that do not exist are skipped, but at least one must exist.
func TestKubeconfigList(t *testing.T) {
	cases := []struct {
		name        string
		files       []string // contents; "" means the file is not created
		wantContext string
		wantServer  string
		wantErr     bool
	}{
		{
			name:        "single file",
			files:       []string{listKubeconfigA},
			wantContext: "ctx-a",
			wantServer:  "https://a.example.com:6443",
		},
		{
			name:        "valid file then minimal file",
			files:       []string{listKubeconfigA, listKubeconfigMinimal},
			wantContext: "ctx-a",
			wantServer:  "https://a.example.com:6443",
		},
		{
			name:        "minimal file then valid file",
			files:       []string{listKubeconfigMinimal, listKubeconfigB},
			wantContext: "ctx-b",
			wantServer:  "https://b.example.com:6443",
		},
		{
			name:        "first file sets the current context",
			files:       []string{listKubeconfigB, listKubeconfigA},
			wantContext: "ctx-b",
			wantServer:  "https://b.example.com:6443",
		},
		{
			name:        "missing file is skipped",
			files:       []string{"", listKubeconfigA},
			wantContext: "ctx-a",
			wantServer:  "https://a.example.com:6443",
		},
		{
			name:    "no listed file exists",
			files:   []string{"", ""},
			wantErr: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			paths := make([]string, 0, len(tc.files))
			for i, content := range tc.files {
				p := filepath.Join(dir, "config-"+string(rune('a'+i)))
				if content != "" {
					if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
						t.Fatalf("write kubeconfig: %v", err)
					}
				}
				paths = append(paths, p)
			}
			t.Setenv("KUBERNETES_SERVICE_HOST", "")
			t.Setenv("KUBERNETES_SERVICE_PORT", "")
			t.Setenv("KUBECONFIG", strings.Join(paths, string(filepath.ListSeparator)))

			ctx, err := (&Client{}).GetCurrentContext()
			if tc.wantErr {
				if err == nil {
					t.Errorf("GetCurrentContext: expected an error, got context %q", ctx)
				}
			} else if err != nil {
				t.Errorf("GetCurrentContext: unexpected error: %v", err)
			} else if ctx != tc.wantContext {
				t.Errorf("GetCurrentContext = %q, want %q", ctx, tc.wantContext)
			}

			config, err := DetectKubeConfig(nil)
			if tc.wantErr {
				if err == nil {
					t.Errorf("DetectKubeConfig: expected an error, got host %q", config.Host)
				}
				return
			}
			if err != nil {
				t.Fatalf("DetectKubeConfig: unexpected error: %v", err)
			}
			if config.Host != tc.wantServer {
				t.Errorf("DetectKubeConfig host = %q, want %q", config.Host, tc.wantServer)
			}
		})
	}
}
