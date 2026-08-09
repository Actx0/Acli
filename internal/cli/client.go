// Copyright 2026 Actx0. All rights reserved.
// License can be found in the LICENSE file.

package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/Actx0/Gctx0"
)

const (
	envAccessKey   = "ACTX0_ACCESS_KEY"
	envWorkspaceID = "ACTX0_WORKSPACE_ID"
	envBaseURL     = "ACTX0_BASE_URL"
)

func resolveAccessKey() string {
	if strings.TrimSpace(accessKey) != "" {
		return strings.TrimSpace(accessKey)
	}
	return strings.TrimSpace(os.Getenv(envAccessKey))
}

func resolveWorkspaceID() string {
	if strings.TrimSpace(workspaceID) != "" {
		return strings.TrimSpace(workspaceID)
	}
	return strings.TrimSpace(os.Getenv(envWorkspaceID))
}

func resolveBaseURL() string {
	if strings.TrimSpace(baseURL) != "" {
		return strings.TrimSpace(baseURL)
	}
	if v := strings.TrimSpace(os.Getenv(envBaseURL)); v != "" {
		return v
	}
	return ""
}

func newClient(requireWorkspace bool) (*gctx0.Client, error) {
	key := resolveAccessKey()
	if key == "" {
		return nil, fmt.Errorf("%s is required (or pass --access-key)", envAccessKey)
	}

	ws := resolveWorkspaceID()
	if requireWorkspace && ws == "" {
		return nil, fmt.Errorf("%s is required (or pass --workspace-id)", envWorkspaceID)
	}

	opts := []gctx0.Option{
		gctx0.WithAccessKey(key),
	}
	if ws != "" {
		opts = append(opts, gctx0.WithWorkspaceId(ws))
	}
	if u := resolveBaseURL(); u != "" {
		opts = append(opts, gctx0.WithBaseURL(u))
	}

	return gctx0.NewClient(opts...), nil
}
