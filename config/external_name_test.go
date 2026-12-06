package config

import (
	"context"
	"testing"

	"github.com/crossplane/upjet/v2/pkg/config"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

func TestWithPlaceholderID(t *testing.T) {
	e := withPlaceholderID(config.IdentifierFromProvider)

	cases := map[string]struct {
		externalName string
		wantID       string
	}{
		"NotCreatedYet": {externalName: "", wantID: emptyIDPlaceholder},
		"Created":       {externalName: "426627eb-1d56-4125-a60a-275633db7574", wantID: "426627eb-1d56-4125-a60a-275633db7574"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			id, err := e.GetIDFn(context.Background(), tc.externalName, nil, nil)
			if err != nil {
				t.Fatalf("GetIDFn: unexpected error: %v", err)
			}
			if id != tc.wantID {
				t.Errorf("GetIDFn: want %q, got %q", tc.wantID, id)
			}
		})
	}

	if _, err := e.GetExternalNameFn(map[string]any{"id": emptyIDPlaceholder}); err == nil {
		t.Error("GetExternalNameFn: want an error for the placeholder ID, got none")
	}
	if _, err := e.GetExternalNameFn(map[string]any{"id": ""}); err == nil {
		t.Error("GetExternalNameFn: want an error for an empty ID, got none")
	}
	name, err := e.GetExternalNameFn(map[string]any{"id": "426627eb-1d56-4125-a60a-275633db7574"})
	if err != nil || name != "426627eb-1d56-4125-a60a-275633db7574" {
		t.Errorf("GetExternalNameFn: want the real ID, got %q, %v", name, err)
	}
}

func TestIdentifierFromAttribute(t *testing.T) {
	const integrationID = "426627eb-1d56-4125-a60a-275633db7574"

	cases := map[string]struct {
		placeholderWhenEmpty bool
		externalName         string
		want                 map[string]any
	}{
		"NotCreatedYetWithPlaceholder":    {placeholderWhenEmpty: true, externalName: "", want: map[string]any{"integration_id": emptyIDPlaceholder}},
		"NotCreatedYetWithoutPlaceholder": {placeholderWhenEmpty: false, externalName: "", want: map[string]any{}},
		"Created":                         {placeholderWhenEmpty: true, externalName: integrationID, want: map[string]any{"integration_id": integrationID}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			e := identifierFromAttribute("integration_id", tc.placeholderWhenEmpty)
			state := map[string]any{}
			e.SetIdentifierArgumentFn(state, tc.externalName)
			if len(state) != len(tc.want) || state["integration_id"] != tc.want["integration_id"] {
				t.Errorf("SetIdentifierArgumentFn: want %v, got %v", tc.want, state)
			}
		})
	}

	e := identifierFromAttribute("integration_id", true)
	for _, value := range []any{nil, "", emptyIDPlaceholder} {
		if _, err := e.GetExternalNameFn(map[string]any{"integration_id": value}); err == nil {
			t.Errorf("GetExternalNameFn: want an error for %v, got none", value)
		}
	}
	name, err := e.GetExternalNameFn(map[string]any{"integration_id": integrationID})
	if err != nil || name != integrationID {
		t.Errorf("GetExternalNameFn: want the integration ID, got %q, %v", name, err)
	}
}

func TestGroupMachineIdentityExternalName(t *testing.T) {
	name, err := groupMachineIdentityExternalName.GetExternalNameFn(map[string]any{"group_id": "g", "identity_id": "i"})
	if err != nil || name != "g/i" {
		t.Errorf("GetExternalNameFn: want \"g/i\", got %q, %v", name, err)
	}
	if _, err := groupMachineIdentityExternalName.GetExternalNameFn(map[string]any{"group_id": "g"}); err == nil {
		t.Error("GetExternalNameFn: want an error without identity_id, got none")
	}
}

func TestWithNotFoundDiagnostic(t *testing.T) {
	e := withNotFoundDiagnostic(config.ExternalName{}, authMethodNotAttached...)

	diagnostic := func(severity tfprotov6.DiagnosticSeverity, detail string) *tfprotov6.Diagnostic {
		return &tfprotov6.Diagnostic{Severity: severity, Summary: "Error reading identity gcp auth", Detail: detail}
	}
	notAttached := `Couldn't read identity gcp auth from Infisical, unexpected error: [status-code=400] [message="The identity does not have GCP Auth attached"]`

	cases := map[string]struct {
		diags []*tfprotov6.Diagnostic
		want  bool
	}{
		"NoDiagnostics": {diags: nil, want: false},
		"MatchingError": {
			diags: []*tfprotov6.Diagnostic{diagnostic(tfprotov6.DiagnosticSeverityError, notAttached)},
			want:  true,
		},
		"MatchingErrorAfterOtherError": {
			diags: []*tfprotov6.Diagnostic{
				diagnostic(tfprotov6.DiagnosticSeverityError, "some other error"),
				diagnostic(tfprotov6.DiagnosticSeverityError, notAttached),
			},
			want: true,
		},
		"WarningWithSameText": {
			diags: []*tfprotov6.Diagnostic{diagnostic(tfprotov6.DiagnosticSeverityWarning, notAttached)},
			want:  false,
		},
		"PartialMatch": {
			diags: []*tfprotov6.Diagnostic{diagnostic(tfprotov6.DiagnosticSeverityError, "The identity does not have permission")},
			want:  false,
		},
		"OtherError": {
			diags: []*tfprotov6.Diagnostic{diagnostic(tfprotov6.DiagnosticSeverityError, "[status-code=500] internal error")},
			want:  false,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := e.IsNotFoundDiagnosticFn(tc.diags); got != tc.want {
				t.Errorf("IsNotFoundDiagnosticFn: want %t, got %t", tc.want, got)
			}
		})
	}
}

func TestPamPlaceholderForbiddenDiagnostic(t *testing.T) {
	e := ExternalNameConfigs["infisical_pam_folder"]

	cases := map[string]struct {
		detail string
		want   bool
	}{
		"PlaceholderID": {
			detail: "CallGetPamFolder Unsuccessful response [GET https://app.infisical.com/api/v1/pam/folders/" + emptyIDPlaceholder + "] [status-code=403] [message=\"You are not allowed to read-folder on pam-resource\"]",
			want:   true,
		},
		"ExistingFolderForbidden": {
			detail: "CallGetPamFolder Unsuccessful response [GET https://app.infisical.com/api/v1/pam/folders/426627eb-1d56-4125-a60a-275633db7574] [status-code=403] [message=\"You are not allowed to read-folder on pam-resource\"]",
			want:   false,
		},
		"PlaceholderIDOtherError": {
			detail: "CallGetPamFolder Unsuccessful response [GET https://app.infisical.com/api/v1/pam/folders/" + emptyIDPlaceholder + "] [status-code=500]",
			want:   false,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			diags := []*tfprotov6.Diagnostic{{Severity: tfprotov6.DiagnosticSeverityError, Detail: tc.detail}}
			if got := e.IsNotFoundDiagnosticFn(diags); got != tc.want {
				t.Errorf("IsNotFoundDiagnosticFn: want %t, got %t", tc.want, got)
			}
		})
	}
}

func TestSsoSettingsPlaceholderDiagnostic(t *testing.T) {
	e := ExternalNameConfigs["infisical_sso_settings"]
	const org = "40b42d9c-0c0b-477b-9e90-6c56e4c58a12"
	detail := func(managed string) string {
		return "The provider credentials belong to organization " + org + ", but this resource manages organization " + managed +
			". Use the credentials of organization " + managed + ", or run terraform state rm to stop managing it."
	}

	cases := map[string]struct {
		detail string
		want   bool
	}{
		"PlaceholderID": {
			detail: detail(emptyIDPlaceholder),
			want:   true,
		},
		"OtherOrganization": {
			detail: detail("426627eb-1d56-4125-a60a-275633db7574"),
			want:   false,
		},
		"OtherError": {
			detail: "Couldn't read SSO settings from Infisical, unexpected error: [status-code=500]",
			want:   false,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			diags := []*tfprotov6.Diagnostic{{Severity: tfprotov6.DiagnosticSeverityError, Detail: tc.detail}}
			if got := e.IsNotFoundDiagnosticFn(diags); got != tc.want {
				t.Errorf("IsNotFoundDiagnosticFn: want %t, got %t", tc.want, got)
			}
		})
	}
}
