// Copyright 2026 High Five Labs
// SPDX-License-Identifier: Apache-2.0

package extensions

import (
	"os"
	"slices"
	"strings"
	"testing"

	"sigs.k8s.io/yaml"

	"github.com/highfivelabs/krm-rest-runtime/descriptor"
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

// A custom integration's client secret and webhook header values are in what
// a read answers. They never reach status, and the masked client secret is
// never copied into a Secret. The integration was made elsewhere, so deleting
// the object leaves it.
func TestSentryAppKeepsSecretsOutOfStatus(t *testing.T) {
	file, err := descriptor.Parse(Types)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range file.Kinds {
		if k.Kind != "IntegrationSentryApp" {
			continue
		}
		for _, f := range []string{"clientSecret", "webhookHeaders"} {
			if !k.IsWriteOnly(f) {
				t.Errorf("IntegrationSentryApp: %s is not write-only, so it would be copied into status", f)
			}
		}
		if len(k.SecretOutputs) != 0 {
			t.Errorf("IntegrationSentryApp: secretOutputs %v would write a masked value to a Secret", k.SecretOutputs)
		}
		if k.Delete != nil {
			t.Error("IntegrationSentryApp: deleting the object would delete the integration")
		}
		return
	}
	t.Error("types.yaml has no IntegrationSentryApp")
}

// A custom integration's webhook headers can hold credentials, which a spec
// field would keep in plain text; a saved query's creator is a person's
// account details, which status must not copy.
func TestSentryAppHeadersAndQueryCreatorStayOut(t *testing.T) {
	raw, err := os.ReadFile("config/crds/integration.sentry.hfl.dev_integrationsentryapps.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "webhookHeaders:") {
		t.Error("IntegrationSentryApp's CRD has a webhookHeaders field")
	}
	f, err := descriptor.Parse(Types)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range [][2]string{{"IntegrationSentryApp", "webhookHeaders"}, {"IntegrationSentryApp", "clientSecret"}, {"DiscoverSavedQuery", "createdBy"}} {
		found := false
		for i := range f.Kinds {
			if f.Kinds[i].Kind == want[0] {
				found = f.Kinds[i].IsWriteOnly(want[1])
			}
		}
		if !found {
			t.Errorf("%s: %s is not write-only, so status would copy it", want[0], want[1])
		}
	}
}
