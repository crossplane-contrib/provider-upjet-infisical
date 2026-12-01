/*
Copyright 2026 Infisical Inc.
*/

package clients

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/google/go-cmp/cmp"
	fwprovider "github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/humoflife/terraform-provider-infisical/xpprovider"

	clusterproject "github.com/crossplane-contrib/provider-upjet-infisical/apis/cluster/project/v1beta1"
	clusterv1beta1 "github.com/crossplane-contrib/provider-upjet-infisical/apis/cluster/v1beta1"
	namespacedproject "github.com/crossplane-contrib/provider-upjet-infisical/apis/namespaced/project/v1beta1"
	namespacedv1beta1 "github.com/crossplane-contrib/provider-upjet-infisical/apis/namespaced/v1beta1"
)

const (
	testHost         = "https://infisical.example.com"
	testSecretName   = "infisical-creds"
	testSecretKey    = "credentials"
	testMRNamespace  = "team-a"
	testClientID     = "client-id"
	testClientSecret = "client-secret"
)

var universalAuthCredentials = `{"auth":{"universal":{"client_id":"` + testClientID + `","client_secret":"` + testClientSecret + `"}}}`

var wantUniversalAuthConfiguration = map[string]any{
	"host": testHost,
	"auth": map[string]any{
		"universal": map[string]any{
			"client_id":     testClientID,
			"client_secret": testClientSecret,
		},
	},
}

func newScheme(t *testing.T) *runtime.Scheme {
	t.Helper()
	scheme := runtime.NewScheme()
	for _, addToScheme := range []func(*runtime.Scheme) error{
		corev1.AddToScheme,
		clusterv1beta1.SchemeBuilder.AddToScheme,
		namespacedv1beta1.SchemeBuilder.AddToScheme,
		clusterproject.SchemeBuilder.AddToScheme,
		namespacedproject.SchemeBuilder.AddToScheme,
	} {
		if err := addToScheme(scheme); err != nil {
			t.Fatal(err)
		}
	}
	return scheme
}

// newRESTMapper returns a REST mapper that knows the scope of the kinds. The
// default REST mapper of the fake client treats every kind as namespaced.
func newRESTMapper(scheme *runtime.Scheme) meta.RESTMapper {
	clusterScopedKinds := map[schema.GroupVersionKind]bool{
		clusterv1beta1.ProviderConfigGroupVersionKind:           true,
		clusterv1beta1.ProviderConfigUsageGroupVersionKind:      true,
		namespacedv1beta1.ClusterProviderConfigGroupVersionKind: true,
		clusterproject.Project_GroupVersionKind:                 true,
	}
	restMapper := meta.NewDefaultRESTMapper(nil)
	for gvk := range scheme.AllKnownTypes() {
		scope := meta.RESTScopeNamespace
		if clusterScopedKinds[gvk] {
			scope = meta.RESTScopeRoot
		}
		restMapper.Add(gvk, scope)
	}
	return restMapper
}

func credentialsSecret(namespace string) *corev1.Secret {
	return credentialsSecretWithData(namespace, universalAuthCredentials)
}

func credentialsSecretWithData(namespace, credentials string) *corev1.Secret {
	return &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: testSecretName, Namespace: namespace},
		Data:       map[string][]byte{testSecretKey: []byte(credentials)},
	}
}

func secretCredentials(secretNamespace string) namespacedv1beta1.ProviderCredentials {
	return namespacedv1beta1.ProviderCredentials{
		Source: xpv2.CredentialsSourceSecret,
		CommonCredentialSelectors: xpv2.CommonCredentialSelectors{
			SecretRef: &xpv2.SecretKeySelector{
				SecretReference: xpv2.SecretReference{Name: testSecretName, Namespace: secretNamespace},
				Key:             testSecretKey,
			},
		},
	}
}

func TestTerraformSetupBuilder(t *testing.T) {
	frameworkProvider := xpprovider.New("test")

	cases := map[string]struct {
		reason  string
		objects []client.Object
		mg      resource.Managed
	}{
		"ClusterScopedManagedResource": {
			reason: "A cluster scoped managed resource uses the cluster scoped ProviderConfig.",
			objects: []client.Object{
				credentialsSecret("crossplane-system"),
				&clusterv1beta1.ProviderConfig{
					ObjectMeta: metav1.ObjectMeta{Name: "default"},
					Spec: clusterv1beta1.ProviderConfigSpec{
						Host: testHost,
						Credentials: clusterv1beta1.ProviderCredentials{
							Source:                    xpv2.CredentialsSourceSecret,
							CommonCredentialSelectors: secretCredentials("crossplane-system").CommonCredentialSelectors,
						},
					},
				},
			},
			mg: &clusterproject.Project{
				ObjectMeta: metav1.ObjectMeta{Name: "project", UID: "uid-1"},
				Spec: clusterproject.ProjectSpec{
					ClusterManagedResourceSpec: xpv2.ClusterManagedResourceSpec{ProviderConfigReference: &xpv2.Reference{Name: "default"}},
				},
			},
		},
		"NamespacedManagedResourceWithProviderConfig": {
			reason: "A namespaced ProviderConfig reads its Secret from the namespace of the managed resource, whatever namespace it names.",
			objects: []client.Object{
				credentialsSecret(testMRNamespace),
				&namespacedv1beta1.ProviderConfig{
					ObjectMeta: metav1.ObjectMeta{Name: "default", Namespace: testMRNamespace},
					Spec: namespacedv1beta1.ProviderConfigSpec{
						Host:        testHost,
						Credentials: secretCredentials("some-other-namespace"),
					},
				},
			},
			mg: &namespacedproject.Project{
				ObjectMeta: metav1.ObjectMeta{Name: "project", Namespace: testMRNamespace, UID: "uid-2"},
				Spec: namespacedproject.ProjectSpec{
					ManagedResourceSpec: xpv2.ManagedResourceSpec{
						ProviderConfigReference: &xpv2.ProviderConfigReference{Kind: "ProviderConfig", Name: "default"},
					},
				},
			},
		},
		"NamespacedManagedResourceWithClusterProviderConfig": {
			reason: "A ClusterProviderConfig reads its Secret from the namespace it names.",
			objects: []client.Object{
				credentialsSecret("crossplane-system"),
				&namespacedv1beta1.ClusterProviderConfig{
					ObjectMeta: metav1.ObjectMeta{Name: "default"},
					Spec: namespacedv1beta1.ProviderConfigSpec{
						Host:        testHost,
						Credentials: secretCredentials("crossplane-system"),
					},
				},
			},
			mg: &namespacedproject.Project{
				ObjectMeta: metav1.ObjectMeta{Name: "project", Namespace: testMRNamespace, UID: "uid-3"},
				Spec: namespacedproject.ProjectSpec{
					ManagedResourceSpec: xpv2.ManagedResourceSpec{
						ProviderConfigReference: &xpv2.ProviderConfigReference{Kind: "ClusterProviderConfig", Name: "default"},
					},
				},
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			scheme := newScheme(t)
			kubeClient := fake.NewClientBuilder().WithScheme(scheme).WithRESTMapper(newRESTMapper(scheme)).WithObjects(tc.objects...).Build()

			setup, err := TerraformSetupBuilder(frameworkProvider)(context.Background(), kubeClient, tc.mg)
			if err != nil {
				t.Fatalf("\n%s\nTerraformSetupBuilder(...): unexpected error: %v", tc.reason, err)
			}
			if setup.FrameworkProvider != frameworkProvider {
				t.Errorf("\n%s\nTerraformSetupBuilder(...): the setup does not carry the framework provider", tc.reason)
			}
			if diff := cmp.Diff(wantUniversalAuthConfiguration, map[string]any(setup.Configuration)); diff != "" {
				t.Errorf("\n%s\nTerraformSetupBuilder(...): -want configuration, +got configuration:\n%s", tc.reason, diff)
			}
			assertFitsProviderSchema(t, frameworkProvider, setup.Configuration)
		})
	}
}

// assertFitsProviderSchema checks that upjet can convert the configuration to
// a value of the provider schema, the way it does before it configures the
// in-process provider.
func assertFitsProviderSchema(t *testing.T, frameworkProvider fwprovider.Provider, configuration map[string]any) {
	t.Helper()
	ctx := context.Background()
	schemaResponse := &fwprovider.SchemaResponse{}
	frameworkProvider.Schema(ctx, fwprovider.SchemaRequest{}, schemaResponse)
	if schemaResponse.Diagnostics.HasError() {
		t.Fatalf("cannot get the provider schema: %v", schemaResponse.Diagnostics)
	}
	configurationJSON, err := json.Marshal(configuration)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tftypes.ValueFromJSONWithOpts(configurationJSON, schemaResponse.Schema.Type().TerraformType(ctx), tftypes.ValueFromJSONOpts{IgnoreUndefinedAttributes: true}); err != nil {
		t.Errorf("the configuration does not fit the provider schema: %v", err)
	}
}

func TestTerraformSetupBuilderOIDC(t *testing.T) {
	const (
		testIdentityID   = "81310d3c-aa51-4299-93df-3a7f983aee1a"
		testFirstToken   = "eyJhbGciOiJSUzI1NiJ9.first.signature"
		testRotatedToken = "eyJhbGciOiJSUzI1NiJ9.rotated.signature"
	)
	oidcCredentials := `{"auth":{"oidc":{"identity_id":"` + testIdentityID + `"}}}`
	wantOIDCConfiguration := map[string]any{
		"host": testHost,
		"auth": map[string]any{
			"oidc": map[string]any{
				"identity_id":                     testIdentityID,
				"token_environment_variable_name": oidcTokenEnvVarName,
			},
		},
	}

	cases := map[string]struct {
		reason       string
		credentials  string
		tokenContent *string
		wantErr      string
	}{
		"ValidOIDCAuth": {
			reason:       "OIDC auth passes the identity and the environment variable that holds the token to the Terraform provider.",
			credentials:  oidcCredentials,
			tokenContent: new(testFirstToken + "\n"),
		},
		"MissingIdentityID": {
			reason:       "OIDC auth without an identity_id is an error.",
			credentials:  `{"auth":{"oidc":{}}}`,
			tokenContent: new(testFirstToken),
			wantErr:      "missing identity_id in oidc auth",
		},
		"MissingTokenFile": {
			reason:      "OIDC auth fails when the token file does not exist.",
			credentials: oidcCredentials,
			wantErr:     "cannot read the OIDC token file",
		},
		"EmptyTokenFile": {
			reason:       "OIDC auth fails when the token file is empty.",
			credentials:  oidcCredentials,
			tokenContent: new("  \n"),
			wantErr:      "is empty",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			tokenPath := filepath.Join(t.TempDir(), "token")
			if tc.tokenContent != nil {
				if err := os.WriteFile(tokenPath, []byte(*tc.tokenContent), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			t.Setenv(OIDCTokenPathEnvVar, tokenPath)
			t.Setenv(oidcTokenEnvVarName, "")

			frameworkProvider := xpprovider.New("test")
			scheme := newScheme(t)
			kubeClient := fake.NewClientBuilder().WithScheme(scheme).WithRESTMapper(newRESTMapper(scheme)).WithObjects(
				credentialsSecretWithData(testMRNamespace, tc.credentials),
				&namespacedv1beta1.ProviderConfig{
					ObjectMeta: metav1.ObjectMeta{Name: "default", Namespace: testMRNamespace},
					Spec:       namespacedv1beta1.ProviderConfigSpec{Host: testHost, Credentials: secretCredentials(testMRNamespace)},
				},
			).Build()
			mg := &namespacedproject.Project{
				ObjectMeta: metav1.ObjectMeta{Name: "project", Namespace: testMRNamespace, UID: "uid-oidc"},
				Spec: namespacedproject.ProjectSpec{
					ManagedResourceSpec: xpv2.ManagedResourceSpec{
						ProviderConfigReference: &xpv2.ProviderConfigReference{Kind: "ProviderConfig", Name: "default"},
					},
				},
			}
			setupFn := TerraformSetupBuilder(frameworkProvider)

			setup, err := setupFn(context.Background(), kubeClient, mg)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("\n%s\nTerraformSetupBuilder(...): want error containing %q, got %v", tc.reason, tc.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("\n%s\nTerraformSetupBuilder(...): unexpected error: %v", tc.reason, err)
			}
			if diff := cmp.Diff(wantOIDCConfiguration, map[string]any(setup.Configuration)); diff != "" {
				t.Errorf("\n%s\nTerraformSetupBuilder(...): -want configuration, +got configuration:\n%s", tc.reason, diff)
			}
			assertFitsProviderSchema(t, frameworkProvider, setup.Configuration)
			if got := os.Getenv(oidcTokenEnvVarName); got != testFirstToken {
				t.Errorf("\n%s\nTerraformSetupBuilder(...): want the trimmed token in %s, got %q", tc.reason, oidcTokenEnvVarName, got)
			}

			// The kubelet rotates the projected token; the next reconcile must export the new one.
			if err := os.WriteFile(tokenPath, []byte(testRotatedToken), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := setupFn(context.Background(), kubeClient, mg); err != nil {
				t.Fatalf("\n%s\nTerraformSetupBuilder(...) after rotation: unexpected error: %v", tc.reason, err)
			}
			if got := os.Getenv(oidcTokenEnvVarName); got != testRotatedToken {
				t.Errorf("\n%s\nTerraformSetupBuilder(...): want the rotated token in %s, got %q", tc.reason, oidcTokenEnvVarName, got)
			}
		})
	}
}

// TestOIDCTokenReachesInfisical configures the in-process Terraform provider
// the way upjet does, and checks that its OIDC login sends the token from the
// token file to Infisical.
func TestOIDCTokenReachesInfisical(t *testing.T) {
	const (
		testIdentityID = "81310d3c-aa51-4299-93df-3a7f983aee1a"
		testToken      = "eyJhbGciOiJSUzI1NiJ9.payload.signature"
	)
	var loginRequestBody map[string]string
	fakeInfisical := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.URL.Path == "/api/v1/auth/oidc-auth/login" {
			if err := json.NewDecoder(r.Body).Decode(&loginRequestBody); err != nil {
				t.Errorf("cannot decode the login request: %v", err)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"accessToken":"infisical-access-token","expiresIn":3600,"tokenType":"Bearer"}`))
			return
		}
		t.Errorf("unexpected request to the fake Infisical: %s %s", r.Method, r.URL.Path)
		w.WriteHeader(http.StatusNotFound)
	}))
	defer fakeInfisical.Close()

	tokenPath := filepath.Join(t.TempDir(), "token")
	if err := os.WriteFile(tokenPath, []byte(testToken), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(OIDCTokenPathEnvVar, tokenPath)
	t.Setenv(oidcTokenEnvVarName, "")

	frameworkProvider := xpprovider.New("test")
	scheme := newScheme(t)
	kubeClient := fake.NewClientBuilder().WithScheme(scheme).WithRESTMapper(newRESTMapper(scheme)).WithObjects(
		credentialsSecretWithData("crossplane-system", `{"auth":{"oidc":{"identity_id":"`+testIdentityID+`"}}}`),
		&namespacedv1beta1.ClusterProviderConfig{
			ObjectMeta: metav1.ObjectMeta{Name: "default"},
			Spec:       namespacedv1beta1.ProviderConfigSpec{Host: fakeInfisical.URL, Credentials: secretCredentials("crossplane-system")},
		},
	).Build()
	mg := &namespacedproject.Project{
		ObjectMeta: metav1.ObjectMeta{Name: "project", Namespace: testMRNamespace, UID: "uid-oidc-login"},
		Spec: namespacedproject.ProjectSpec{
			ManagedResourceSpec: xpv2.ManagedResourceSpec{
				ProviderConfigReference: &xpv2.ProviderConfigReference{Kind: "ClusterProviderConfig", Name: "default"},
			},
		},
	}

	ctx := context.Background()
	setup, err := TerraformSetupBuilder(frameworkProvider)(ctx, kubeClient, mg)
	if err != nil {
		t.Fatalf("TerraformSetupBuilder(...): unexpected error: %v", err)
	}

	schemaResponse := &fwprovider.SchemaResponse{}
	frameworkProvider.Schema(ctx, fwprovider.SchemaRequest{}, schemaResponse)
	providerConfigType := schemaResponse.Schema.Type().TerraformType(ctx)
	configurationJSON, err := json.Marshal(setup.Configuration)
	if err != nil {
		t.Fatal(err)
	}
	configurationValue, err := tftypes.ValueFromJSONWithOpts(configurationJSON, providerConfigType, tftypes.ValueFromJSONOpts{IgnoreUndefinedAttributes: true})
	if err != nil {
		t.Fatal(err)
	}
	dynamicConfiguration, err := tfprotov6.NewDynamicValue(providerConfigType, configurationValue)
	if err != nil {
		t.Fatal(err)
	}
	configureResponse, err := providerserver.NewProtocol6(frameworkProvider)().ConfigureProvider(ctx, &tfprotov6.ConfigureProviderRequest{Config: &dynamicConfiguration})
	if err != nil {
		t.Fatalf("ConfigureProvider(...): unexpected error: %v", err)
	}
	for _, diagnostic := range configureResponse.Diagnostics {
		if diagnostic.Severity == tfprotov6.DiagnosticSeverityError {
			t.Fatalf("ConfigureProvider(...): %s: %s", diagnostic.Summary, diagnostic.Detail)
		}
	}

	want := map[string]string{"identityId": testIdentityID, "jwt": testToken}
	if diff := cmp.Diff(want, loginRequestBody); diff != "" {
		t.Errorf("OIDC login request: -want body, +got body:\n%s", diff)
	}
}
