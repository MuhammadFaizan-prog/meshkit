package kubernetes

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/meshery/meshkit/models"
	"github.com/meshery/meshkit/utils"
	"github.com/pkg/errors"
	"gopkg.in/yaml.v3"
	"k8s.io/client-go/tools/clientcmd"
)

// isKubeconfigList reports whether a KUBECONFIG value lists more than one
// file, joined by filepath.ListSeparator (":" on Unix, ";" on Windows).
func isKubeconfigList(kubeconfig string) bool {
	return len(filepath.SplitList(kubeconfig)) > 1
}

// mergeKubeconfigList loads every file listed in a KUBECONFIG value and merges
// them the way kubectl does, with client-go's loading rules: the first file
// that sets a value wins and files that do not exist are skipped. KUBECONFIG
// is an explicit target, so when none of the listed files exists it returns
// an error instead of falling back to the default kubeconfig.
func mergeKubeconfigList(kubeconfig string) ([]byte, error) {
	var paths []string
	found := false
	for _, path := range filepath.SplitList(kubeconfig) {
		if path == "" {
			continue
		}
		paths = append(paths, path)
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			found = true
		}
	}
	if !found {
		return nil, fmt.Errorf("none of the files listed in KUBECONFIG exist: %s", strings.Join(paths, string(filepath.ListSeparator)))
	}

	rules := &clientcmd.ClientConfigLoadingRules{Precedence: paths}
	config, err := rules.Load()
	if err != nil {
		return nil, err
	}
	return clientcmd.Write(*config)
}

func (c *Client) GetKubeConfig() (*models.Kubeconfig, error) {
	// Look for kubeconfig from the path mentioned in $KUBECONFIG
	kubeconfig := os.Getenv("KUBECONFIG")
	if kubeconfig == "" {
		kubeconfig = filepath.Join(utils.GetHome(), ".kube", "config")
	}

	var file []byte
	var err error
	if isKubeconfigList(kubeconfig) {
		file, err = mergeKubeconfigList(kubeconfig)
	} else {
		file, err = os.ReadFile(kubeconfig)
	}
	if err != nil {
		err = errors.Wrap(err, "could not read kubeconfig:")
		return nil, err
	}
	// Decode into a value, not a pointer: an empty file, or one holding only a comment
	// or null, decodes without error, which would leave a pointer nil and return
	// (nil, nil) for callers to dereference.
	var config models.Kubeconfig
	if err := yaml.Unmarshal(file, &config); err != nil {
		return nil, err
	}

	return &config, nil
}

func (c *Client) GetCurrentContext() (string, error) {
	config, err := c.GetKubeConfig()
	if err != nil {
		return "", err
	}

	return config.CurrentContext, nil
}
