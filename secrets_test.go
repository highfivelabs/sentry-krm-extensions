// Copyright 2026 High Five Labs
// SPDX-License-Identifier: Apache-2.0

package extensions

import (
	"os"
	"slices"
	"strings"
	"testing"

	"sigs.k8s.io/yaml"
)

// A project's securityToken is a secret the API answers: it goes to
// spec.writeSecretRef, never into the spec or the status.
func TestProjectSecurityTokenStaysSecret(t *testing.T) {
	raw, err := os.ReadFile("types.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var types struct {
		Kinds []struct {
			Kind          string   `json:"kind"`
			SecretOutputs []string `json:"secretOutputs"`
		} `json:"kinds"`
	}
	if err := yaml.Unmarshal(raw, &types); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, k := range types.Kinds {
		if k.Kind == "Project" {
			found = slices.Contains(k.SecretOutputs, "securityToken")
		}
	}
	if !found {
		t.Error("types.yaml: Project's secretOutputs lost securityToken, so it would be copied into status")
	}
	crd, err := os.ReadFile("config/crds/project.sentry.hfl.dev_projects.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(crd), " securityToken:\n") {
		t.Error("the Project CRD has securityToken as a field, which holds it in plain text")
	}
}
