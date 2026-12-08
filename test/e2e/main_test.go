//go:build e2e

/*
Copyright 2026 Infisical Inc.
*/

// Package e2e tests the provider in a real Kubernetes cluster with Crossplane,
// against a real Infisical instance. test/e2e/run.sh prepares the cluster and
// runs these tests. See test/e2e/README.md.
package e2e

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/crossplane/crossplane-runtime/v2/pkg/fieldpath"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/kubernetes"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client"
	ctrlconfig "sigs.k8s.io/controller-runtime/pkg/client/config"
	"sigs.k8s.io/yaml"
)

const (
	// apiVersion is the API version of every kind.
	apiVersion = "v1beta1"
	// clusterRootGroup and namespacedRootGroup are the root API groups of
	// the cluster scoped and the namespaced managed resources.
	clusterRootGroup    = "infisical.crossplane.io"
	namespacedRootGroup = "infisical.m.crossplane.io"

	// providerNamespace is the namespace of Crossplane and the provider.
	providerNamespace = "crossplane-system"
	// runLabel marks every object of a test run, for the final cleanup.
	runLabel = "e2e.infisical.com/run"

	pollInterval     = 5 * time.Second
	reconcileTimeout = 10 * time.Minute
)

// scope is the scope of the managed resources of a set.
type scope string

const (
	clusterScoped scope = "cluster"
	namespaced    scope = "namespaced"
)

var scopes = []scope{clusterScoped, namespaced}

// testNamespace is the namespace of the namespaced managed resources, and of
// their ProviderConfig and its credentials Secret. run.sh creates them.
const testNamespace = "e2e"

// settings are the settings of the test run, from environment variables.
var settings struct {
	runID              string
	infisicalHost      string
	orgID              string
	userEmail          string
	githubConnectionID string
	githubRepoOwner    string
	githubRepoName     string
	oidcIdentityID     string
	// ssoEmailDomain is an email domain that the organization verified.
	// Infisical only accepts an SSO configuration in an organization with a
	// verified domain: without it, TestSSO does not test SsoOidc.
	ssoEmailDomain string
	// selfHostedOIDCIssuer is the service account issuer of the kind
	// cluster, which run.sh publishes in S3, and providerServiceAccount the
	// service account of the provider pod. TestSelfHostedOIDC needs both.
	selfHostedOIDCIssuer   string
	providerServiceAccount string
	aws                    awsSettings
	// serversHost and serversPassword are the address and the password of
	// the servers on the EC2 instance of the run, which run.sh starts.
	serversHost     string
	serversPassword string
}

// awsSettings are the optional settings of the tests of the AWS kinds. See
// test/e2e/README.md for the AWS resources they need.
type awsSettings struct {
	accessKeyID     string
	secretAccessKey string
	region          string
	kmsKeyID        string
	// pamRoleARN is the role of the PAM AWS IAM account, which
	// test/e2e/aws-setup.sh creates and Infisical assumes.
	pamRoleARN string
	// loadBalancerARN and listenerARN are the load balancer that run.sh
	// creates for the run, and its HTTPS listener.
	loadBalancerARN string
	listenerARN     string
}

// configured reports whether all AWS settings are set.
func (a awsSettings) configured() bool {
	return a.accessKeyID != "" && a.secretAccessKey != "" && a.region != "" && a.kmsKeyID != ""
}

// awsRotationUser returns the name of the IAM user whose access keys the
// secret rotation of the scope rotates. run.sh creates one user per run and
// scope with this name, and deletes it after the tests.
func awsRotationUser(sc scope) string {
	return "infisical-e2e-rotation-" + settings.runID + "-" + string(sc)[:4]
}

var kube client.Client

// clientset reads the logs of the gateways of the tests.
var clientset kubernetes.Interface

func TestMain(m *testing.M) {
	// run.sh also checks these required settings, and the INFISICAL_HOST,
	// INFISICAL_CLIENT_ID and INFISICAL_CLIENT_SECRET for the ProviderConfig.
	var missing []string
	get := func(name string) string {
		v := os.Getenv(name)
		if v == "" {
			missing = append(missing, name)
		}
		return v
	}
	settings.runID = get("E2E_RUN_ID")
	settings.infisicalHost = get("INFISICAL_HOST")
	settings.orgID = get("INFISICAL_ORG_ID")
	settings.userEmail = get("INFISICAL_USER_EMAIL")
	if len(missing) > 0 {
		fmt.Fprintf(os.Stderr, "missing required environment variables: %s\n", strings.Join(missing, ", "))
		os.Exit(1)
	}
	// Check the fixtures of all objects, before the settings below leave some
	// of them out.
	if problems := checkFixtures(); len(problems) > 0 {
		fmt.Fprintf(os.Stderr, "the test fixtures do not match the test objects in objects_test.go:\n  %s\n", strings.Join(problems, "\n  "))
		os.Exit(1)
	}
	// The GitHub settings are optional. Without all of them, the test of the
	// GitHub secret sync does not run.
	settings.githubConnectionID = os.Getenv("INFISICAL_GITHUB_CONNECTION_ID")
	settings.githubRepoOwner = os.Getenv("INFISICAL_GITHUB_REPO_OWNER")
	settings.githubRepoName = os.Getenv("INFISICAL_GITHUB_REPO_NAME")
	// Optional: the identity that TestOIDCAuth logs in as. run.sh only runs
	// TestOIDCAuth when it can also get a GitHub Actions OIDC token.
	settings.oidcIdentityID = os.Getenv("INFISICAL_OIDC_IDENTITY_ID")
	settings.ssoEmailDomain = os.Getenv("INFISICAL_E2E_SSO_EMAIL_DOMAIN")
	// Optional: run.sh sets these when it published the issuer of the kind
	// cluster, for TestSelfHostedOIDC.
	settings.selfHostedOIDCIssuer = os.Getenv("INFISICAL_E2E_SELF_HOSTED_OIDC_ISSUER")
	settings.providerServiceAccount = os.Getenv("INFISICAL_E2E_PROVIDER_SERVICE_ACCOUNT")
	// Optional: without all AWS settings, the AWS kinds are not tested.
	settings.aws = awsSettings{
		accessKeyID:     os.Getenv("INFISICAL_E2E_AWS_ACCESS_KEY_ID"),
		secretAccessKey: os.Getenv("INFISICAL_E2E_AWS_SECRET_ACCESS_KEY"),
		region:          os.Getenv("INFISICAL_E2E_AWS_REGION"),
		kmsKeyID:        os.Getenv("INFISICAL_E2E_AWS_KMS_KEY_ID"),
		// Optional: run.sh sets these.
		pamRoleARN:      os.Getenv("INFISICAL_E2E_AWS_PAM_ROLE_ARN"),
		loadBalancerARN: os.Getenv("INFISICAL_E2E_AWS_LOAD_BALANCER_ARN"),
		listenerARN:     os.Getenv("INFISICAL_E2E_AWS_LISTENER_ARN"),
	}
	if !settings.aws.configured() {
		var skippedNames []string
		objects, skippedNames = withoutAWS(objects)
		fmt.Fprintf(os.Stderr, "the INFISICAL_E2E_AWS_* settings are not all set: these objects need AWS and are not tested: %s\n", strings.Join(skippedNames, ", "))
	}
	// Optional: run.sh sets these when it started the EC2 servers.
	settings.serversHost = os.Getenv("INFISICAL_E2E_SERVERS_HOST")
	settings.serversPassword = os.Getenv("INFISICAL_E2E_SERVERS_PASSWORD")
	if settings.serversHost == "" || settings.serversPassword == "" {
		var skippedNames []string
		objects, skippedNames = withoutObjects(objects, func(o object) bool { return o.servers })
		fmt.Fprintf(os.Stderr, "INFISICAL_E2E_SERVERS_HOST or INFISICAL_E2E_SERVERS_PASSWORD is not set: these objects need the EC2 servers and are not tested: %s\n", strings.Join(skippedNames, ", "))
	}
	if _, tested := findObject(pamAwsIamAccountFile); tested && settings.aws.pamRoleARN == "" {
		fmt.Fprintln(os.Stderr, "INFISICAL_E2E_AWS_PAM_ROLE_ARN is not set: the PAM AWS IAM account is not tested")
		objects = withoutObject(objects, pamAwsIamAccountFile)
	}
	if settings.aws.loadBalancerARN == "" || settings.aws.listenerARN == "" {
		var skippedNames []string
		objects, skippedNames = withoutObjects(objects, func(o object) bool { return o.loadBalancer })
		if len(skippedNames) > 0 {
			fmt.Fprintf(os.Stderr, "INFISICAL_E2E_AWS_LOAD_BALANCER_ARN or INFISICAL_E2E_AWS_LISTENER_ARN is not set: these objects need the load balancer of the run and are not tested: %s\n", strings.Join(skippedNames, ", "))
		}
	}
	if settings.githubConnectionID == "" || settings.githubRepoOwner == "" || settings.githubRepoName == "" {
		fmt.Fprintln(os.Stderr, "INFISICAL_GITHUB_CONNECTION_ID, INFISICAL_GITHUB_REPO_OWNER or INFISICAL_GITHUB_REPO_NAME is not set: the GitHub secret sync is not tested")
		objects = withoutObject(objects, githubSecretSyncFile)
	}
	// Groups, secret approval policies, project templates and a fourth
	// environment need a paid Infisical plan. Unless the organization has one,
	// those objects are not tested.
	if os.Getenv("INFISICAL_E2E_PAID_PLAN") != "true" {
		var skippedNames []string
		objects, skippedNames = withoutPaidPlan(objects)
		fmt.Fprintf(os.Stderr, "INFISICAL_E2E_PAID_PLAN is not \"true\": these objects need a paid Infisical plan and are not tested: %s\n", strings.Join(skippedNames, ", "))
	}
	// Optional, for local runs: E2E_SKIP_GROUPS is a comma separated list of
	// short API groups, such as "certmanager,kms", whose objects are not
	// tested. Only groups whose objects no other object needs can be skipped.
	if skipGroups := os.Getenv("E2E_SKIP_GROUPS"); skipGroups != "" {
		var groups []string
		for _, group := range strings.Split(skipGroups, ",") {
			groups = append(groups, strings.TrimSpace(group))
		}
		objects = withoutGroups(objects, groups)
		fmt.Fprintf(os.Stderr, "E2E_SKIP_GROUPS is set: the objects of these API groups are not tested: %s\n", skipGroups)
	}

	cfg, err := ctrlconfig.GetConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, "cannot get the kubeconfig: %v\n", err)
		os.Exit(1)
	}
	s := runtime.NewScheme()
	if err := clientgoscheme.AddToScheme(s); err != nil {
		fmt.Fprintf(os.Stderr, "cannot build the scheme: %v\n", err)
		os.Exit(1)
	}
	if kube, err = client.New(cfg, client.Options{Scheme: s}); err != nil {
		fmt.Fprintf(os.Stderr, "cannot create the Kubernetes client: %v\n", err)
		os.Exit(1)
	}
	if clientset, err = kubernetes.NewForConfig(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "cannot create the Kubernetes clientset: %v\n", err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}

// set is the group of test objects of one scope that a test creates.
type set struct {
	scope          scope
	prefix         string
	providerConfig string
	// clusterProviderConfig makes the namespaced objects of the set refer to
	// the ClusterProviderConfig named providerConfig instead of the
	// ProviderConfig in their namespace.
	clusterProviderConfig bool
	projectID             string
	// userID is the ID of the user of INFISICAL_USER_EMAIL, from the
	// ProjectUser.
	userID string
	// gatewayID is the ID of the Gateway, which runs in the cluster.
	gatewayID string
	// pamAccountID is the ID of the AccountPostgres, for the objects that
	// give access to it.
	pamAccountID string
	// sshConnectionID is the ID of the AppConnectionSsh, for the Linux
	// server certificate sync.
	sshConnectionID string
	// certificateSyncID is the ID of the AwsCertificateManager certificate
	// sync, for the certificate sync Certificate.
	certificateSyncID string
	// kubernetesToken and kubernetesCA are the token and the CA certificate
	// of the service account of test/e2e/servers.yaml.
	kubernetesToken string
	kubernetesCA    string
	// postgresPassword, mongodbPassword, sshPassword and vaultToken are the
	// passwords of the servers of test/e2e/servers.yaml, which run.sh
	// generates for each run.
	postgresPassword string
	mongodbPassword  string
	sshPassword      string
	vaultToken       string
}

func newSet(sc scope, prefix, providerConfig string) *set {
	return &set{scope: sc, prefix: prefix, providerConfig: providerConfig}
}

// namespace returns the namespace of the objects of the set, "" for cluster
// scoped objects.
func (s *set) namespace() string {
	if s.scope == namespaced {
		return testNamespace
	}
	return ""
}

// gvk returns the GroupVersionKind of the object in the scope of the set.
func (s *set) gvk(o object) schema.GroupVersionKind {
	rootGroup := clusterRootGroup
	if s.scope == namespaced {
		rootGroup = namespacedRootGroup
	}
	return schema.GroupVersionKind{Group: o.shortGroup + "." + rootGroup, Version: apiVersion, Kind: o.kind}
}

// replacer returns the values of the placeholders in the test fixtures.
func (s *set) replacer() *strings.Replacer {
	projectID := s.projectID
	if projectID == "" {
		projectID = "00000000-0000-0000-0000-000000000000"
	}
	userID := s.userID
	if userID == "" {
		userID = "00000000-0000-0000-0000-000000000000"
	}
	gatewayID := s.gatewayID
	if gatewayID == "" {
		gatewayID = "00000000-0000-0000-0000-000000000000"
	}
	pamAccountID := s.pamAccountID
	if pamAccountID == "" {
		pamAccountID = "00000000-0000-0000-0000-000000000000"
	}
	sshConnectionID := s.sshConnectionID
	if sshConnectionID == "" {
		sshConnectionID = "00000000-0000-0000-0000-000000000000"
	}
	certificateSyncID := s.certificateSyncID
	if certificateSyncID == "" {
		certificateSyncID = "00000000-0000-0000-0000-000000000000"
	}
	// The CA certificate has several lines: it goes into the fixtures as a
	// JSON string, which YAML reads as a double-quoted string.
	kubernetesCA, err := json.Marshal(s.kubernetesCA)
	if err != nil {
		panic(err)
	}
	// now is the start of the validity of the CA certificate.
	now := time.Now().UTC().Truncate(time.Second)
	return strings.NewReplacer(
		"__PREFIX__", s.prefix,
		"__RUN_ID__", settings.runID,
		"__PROVIDER_CONFIG__", s.providerConfig,
		"__PROJECT_ID__", projectID,
		"__ORG_ID__", settings.orgID,
		"__USER_EMAIL__", settings.userEmail,
		"__USER_ID__", userID,
		"__GATEWAY_ID__", gatewayID,
		"__PAM_ACCOUNT_ID__", pamAccountID,
		"__POSTGRES_HOST__", postgresHost,
		"__MONGODB_HOST__", mongodbHost,
		"__SERVERS_HOST__", settings.serversHost,
		"__SCOPE__", string(s.scope)[:4],
		"__SCOPE_UPPER__", strings.ToUpper(string(s.scope)[:4]),
		"__SSH_HOST__", sshHost,
		"__SSH_CONNECTION_ID__", sshConnectionID,
		"__VAULT_URL__", vaultURL,
		"__KUBERNETES_URL__", kubernetesURL,
		"__KUBERNETES_CA__", string(kubernetesCA),
		"__GITHUB_CONNECTION_ID__", settings.githubConnectionID,
		"__GITHUB_REPO_OWNER__", settings.githubRepoOwner,
		"__GITHUB_REPO_NAME__", settings.githubRepoName,
		"__SSO_EMAIL_DOMAIN__", settings.ssoEmailDomain,
		"__AWS_ACCESS_KEY_ID__", settings.aws.accessKeyID,
		"__AWS_REGION__", settings.aws.region,
		"__AWS_KMS_KEY_ID__", settings.aws.kmsKeyID,
		"__AWS_PAM_ROLE_ARN__", settings.aws.pamRoleARN,
		"__AWS_LOAD_BALANCER_ARN__", settings.aws.loadBalancerARN,
		"__AWS_LISTENER_ARN__", settings.aws.listenerARN,
		"__CERTIFICATE_SYNC_ID__", certificateSyncID,
		"__AWS_ROTATION_USER__", awsRotationUser(s.scope),
		"__SUB_ORG_SLUG__", s.subOrganizationSlug(),
		"__SELF_HOSTED_OIDC_ISSUER__", settings.selfHostedOIDCIssuer,
		"__PROVIDER_SERVICE_ACCOUNT__", settings.providerServiceAccount,
		"__SUB_ORG_PROVIDER_CONFIG__", s.subOrganizationProviderConfig(),
		"__NOT_BEFORE__", now.Format(time.RFC3339),
		"__NOT_AFTER__", now.AddDate(1, 0, 0).Format(time.RFC3339),
	)
}

// render returns the test fixture of the object in the scope of the set. The
// fixtures are cluster scoped. A namespaced object gets the namespaced API
// group, the namespace of the set, a reference to the namespaced
// ProviderConfig, and Secret references without a namespace, because a
// namespaced managed resource can only read Secrets in its own namespace.
func (s *set) render(t *testing.T, o object) *unstructured.Unstructured {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", o.file+".yaml"))
	if err != nil {
		t.Fatalf("cannot read the fixture: %v", err)
	}
	u := &unstructured.Unstructured{}
	if err := yaml.Unmarshal([]byte(s.replacer().Replace(string(raw))), &u.Object); err != nil {
		t.Fatalf("cannot parse the fixture %s: %v", o.file, err)
	}
	u.SetGroupVersionKind(s.gvk(o))
	if s.scope == namespaced {
		u.SetNamespace(testNamespace)
		providerConfigKind := "ProviderConfig"
		if s.clusterProviderConfig {
			providerConfigKind = "ClusterProviderConfig"
		}
		if err := unstructured.SetNestedField(u.Object, providerConfigKind, "spec", "providerConfigRef", "kind"); err != nil {
			t.Fatal(err)
		}
		forProvider, _, _ := unstructured.NestedMap(u.Object, "spec", "forProvider")
		removeSecretRefNamespaces(forProvider)
		if err := unstructured.SetNestedMap(u.Object, forProvider, "spec", "forProvider"); err != nil {
			t.Fatal(err)
		}
		unstructured.RemoveNestedField(u.Object, "spec", "writeConnectionSecretToRef", "namespace")
	}
	return u
}

// removeSecretRefNamespaces removes the namespace of the Secret references in
// the fields, at any depth.
func removeSecretRefNamespaces(fields map[string]any) {
	for key, value := range fields {
		nested, ok := value.(map[string]any)
		if !ok {
			continue
		}
		if strings.HasSuffix(key, "SecretRef") {
			delete(nested, "namespace")
			continue
		}
		removeSecretRefNamespaces(nested)
	}
}

// renderJSON replaces the placeholders in a JSON value of a test case and
// parses it.
func (s *set) renderJSON(t *testing.T, raw string) any {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(s.replacer().Replace(raw)), &v); err != nil {
		t.Fatalf("invalid JSON in a test case %q: %v", raw, err)
	}
	return v
}

// name returns the Kubernetes name of the object in this set.
func (s *set) name(o object) string {
	return s.prefix + "-" + o.name
}

// get returns the object.
func (s *set) get(ctx context.Context, o object) (*unstructured.Unstructured, error) {
	u := &unstructured.Unstructured{}
	u.SetGroupVersionKind(s.gvk(o))
	err := kube.Get(ctx, types.NamespacedName{Name: s.name(o), Namespace: s.namespace()}, u)
	return u, err
}

// create creates the object and the Kubernetes Secret that its fixture
// references: the value of a Secret, the token reviewer JWT of a
// KubernetesAuth, the URL of a Webhook, or the AWS access key of the AWS
// kinds. The Secret is in the namespace
// that the fixture or the scope uses.
func (s *set) create(t *testing.T, o object) {
	t.Helper()
	ctx := context.Background()
	switch o.kind {
	case "Secret":
		s.createKubernetesSecret(t, s.prefix+"-secret-value", "value", "e2e-value")
	case "KubernetesAuth":
		s.createKubernetesSecret(t, s.prefix+"-kubernetes-auth-jwt", "token", s.kubernetesToken)
	case "Webhook":
		s.createKubernetesSecret(t, s.prefix+"-webhook-url", "url", "https://example.com/infisical-e2e-webhook")
	case "SubOrganizationGroup":
		s.createSubOrganizationProviderConfig(t)
	case "AccountPostgres", "SqlDatabase":
		s.createKubernetesSecret(t, s.prefix+"-postgres", "password", s.postgresPassword)
	case "SsoOidc":
		s.createKubernetesSecret(t, s.prefix+"-oidc-client-secret", "clientSecret", "e2e-client-secret-"+settings.runID)
	case "AccountMongodb":
		s.createKubernetesSecret(t, s.prefix+"-mongodb", "password", s.mongodbPassword)
	case "AccountSsh", "AppConnectionSsh":
		s.createKubernetesSecret(t, s.prefix+"-ssh", "password", s.sshPassword)
	case "AppConnectionHashicorpVault":
		s.createKubernetesSecret(t, s.prefix+"-vault", "token", s.vaultToken)
	case "AccountKubernetes", "Kubernetes":
		s.createKubernetesSecret(t, s.prefix+"-kubernetes-token", "token", s.kubernetesToken)
	}
	if o.servers {
		// The master key of LiteLLM is the password with the prefix sk-
		// (ec2-servers.sh).
		s.createKubernetesSecretData(t, s.prefix+"-servers", map[string]string{
			"password": settings.serversPassword,
			"apiKey":   "sk-" + settings.serversPassword,
		})
	}
	if o.aws {
		s.createKubernetesSecretData(t, s.prefix+"-aws", map[string]string{
			"accessKeyId":     settings.aws.accessKeyID,
			"secretAccessKey": settings.aws.secretAccessKey,
		})
	}
	u := s.render(t, o)
	if err := kube.Create(ctx, u); err != nil {
		t.Fatalf("cannot create %s %s: %v", u.GroupVersionKind(), s.name(o), err)
	}
	t.Logf("created %s %s", u.GroupVersionKind(), s.name(o))
}

// createKubernetesSecret creates a Kubernetes Secret with one key that a
// fixture references.
func (s *set) createKubernetesSecret(t *testing.T, name, key, value string) {
	t.Helper()
	s.createKubernetesSecretData(t, name, map[string]string{key: value})
}

// createKubernetesSecretData creates a Kubernetes Secret with the data that a
// fixture references, unless it exists.
func (s *set) createKubernetesSecretData(t *testing.T, name string, data map[string]string) {
	t.Helper()
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: s.secretNamespace(), Labels: map[string]string{runLabel: settings.runID}},
		StringData: data,
	}
	if err := kube.Create(context.Background(), secret); err != nil && !apierrors.IsAlreadyExists(err) {
		t.Fatalf("cannot create the Kubernetes Secret %s: %v", name, err)
	}
}

// secretNamespace returns the namespace of the Kubernetes Secrets that the
// objects of the set reference.
func (s *set) secretNamespace() string {
	if s.scope == namespaced {
		return testNamespace
	}
	return providerNamespace
}

// createAll creates all objects, one tier after the other: first the parents,
// then the objects that others need, such as an auth method that a client
// secret belongs to, then the rest. Each tier is reconciled before the next
// one is created. The Secret has no reference to the Project, so it is
// created when the Project has an ID. The approval policy of the cert manager
// application needs the ID of the user, which the ProjectUser reports. The
// gateway starts when the Gateway and its EnrollmentToken exist, before the
// objects that connect through it.
func (s *set) createAll(t *testing.T) {
	t.Helper()
	for _, current := range []tier{parentTier, dependencyTier} {
		for _, o := range objects {
			if o.tier() == current {
				s.create(t, o)
			}
		}
		for _, o := range objects {
			if o.tier() == current {
				s.waitReconciled(t, o)
			}
		}
		if current == parentTier {
			project, err := s.get(context.Background(), objectByFile("project"))
			if err != nil {
				t.Fatalf("cannot get the Project: %v", err)
			}
			s.projectID, _ = fieldString(project, "status.atProvider.id")
			if needsGateway() {
				s.startGateway(t)
			}
		}
		if current == dependencyTier {
			projectUser, err := s.get(context.Background(), objectByFile("projectuser"))
			if err != nil {
				t.Fatalf("cannot get the ProjectUser: %v", err)
			}
			s.userID, err = fieldString(projectUser, "status.atProvider.user.id")
			if err != nil || s.userID == "" {
				t.Fatalf("the ProjectUser reports no status.atProvider.user.id, which the approval policy needs: %v", err)
			}
			if account, ok := findObject("pamaccountpostgres"); ok {
				u, err := s.get(context.Background(), account)
				if err != nil {
					t.Fatalf("cannot get the AccountPostgres: %v", err)
				}
				if s.pamAccountID, err = fieldString(u, "status.atProvider.id"); err != nil || s.pamAccountID == "" {
					t.Fatalf("the AccountPostgres reports no status.atProvider.id: %v", err)
				}
			}
			if connection, ok := findObject("appconnectionssh"); ok {
				u, err := s.get(context.Background(), connection)
				if err != nil {
					t.Fatalf("cannot get the AppConnectionSsh: %v", err)
				}
				if s.sshConnectionID, err = fieldString(u, "status.atProvider.id"); err != nil || s.sshConnectionID == "" {
					t.Fatalf("the AppConnectionSsh reports no status.atProvider.id: %v", err)
				}
			}
			if certificateSync, ok := findObject("certificatesyncawscertificatemanager"); ok {
				u, err := s.get(context.Background(), certificateSync)
				if err != nil {
					t.Fatalf("cannot get the AwsCertificateManager: %v", err)
				}
				if s.certificateSyncID, err = fieldString(u, "status.atProvider.id"); err != nil || s.certificateSyncID == "" {
					t.Fatalf("the AwsCertificateManager reports no status.atProvider.id: %v", err)
				}
				recordCertificateSyncID(t, s.certificateSyncID)
			}
		}
	}
	for _, o := range objects {
		if o.tier() == childTier {
			s.create(t, o)
		}
	}
}

// waitReconciled waits until the provider reconciled the object: Ready and
// Synced.
func (s *set) waitReconciled(t *testing.T, o object) {
	t.Helper()
	s.waitReconciledWithin(t, o, reconcileTimeout)
}

// waitReconciledWithin waits until the provider reconciled the object, for at
// most the timeout.
func (s *set) waitReconciledWithin(t *testing.T, o object, timeout time.Duration) {
	t.Helper()
	waitFor(t, timeout, func() (bool, string) {
		u, err := s.get(context.Background(), o)
		if err != nil {
			return false, err.Error()
		}
		ready, readyMsg := condition(u, "Ready")
		synced, syncedMsg := condition(u, "Synced")
		return ready == "True" && synced == "True", fmt.Sprintf("Ready=%s %s / Synced=%s %s", ready, readyMsg, synced, syncedMsg)
	})
}

// update applies the update of the test case and waits until Infisical
// reports the new value.
func (s *set) update(t *testing.T, o object) {
	t.Helper()
	up := o.update
	if up == nil {
		t.Skip("no update test for this kind")
	}
	ctx := context.Background()
	patch, err := json.Marshal(map[string]any{"spec": map[string]any{"forProvider": s.renderJSON(t, up.set)}})
	if err != nil {
		t.Fatal(err)
	}
	u := &unstructured.Unstructured{}
	u.SetGroupVersionKind(s.gvk(o))
	u.SetName(s.name(o))
	u.SetNamespace(s.namespace())
	if err := kube.Patch(ctx, u, client.RawPatch(types.MergePatchType, patch)); err != nil {
		t.Fatalf("cannot update %s: %v", o.kind, err)
	}
	want := s.renderJSON(t, up.want)
	waitFor(t, reconcileTimeout, func() (bool, string) {
		got, err := s.get(ctx, o)
		if err != nil {
			return false, err.Error()
		}
		v, _ := fieldpath.Pave(got.Object).GetValue(up.check)
		if !contains(v, want) {
			return false, fmt.Sprintf("%s is %s, want %s", up.check, jsonString(v), jsonString(want))
		}
		synced, msg := condition(got, "Synced")
		return synced == "True", "Synced=" + synced + " " + msg
	})
}

// delete deletes the object and waits until it is gone.
func (s *set) delete(t *testing.T, o object) {
	t.Helper()
	ctx := context.Background()
	u, err := s.get(ctx, o)
	if apierrors.IsNotFound(err) {
		return
	}
	if err != nil {
		t.Fatalf("cannot get %s: %v", o.kind, err)
	}
	if err := kube.Delete(ctx, u); err != nil && !apierrors.IsNotFound(err) {
		t.Fatalf("cannot delete %s: %v", o.kind, err)
	}
	waitFor(t, reconcileTimeout, func() (bool, string) {
		got, err := s.get(ctx, o)
		if apierrors.IsNotFound(err) {
			return true, ""
		}
		if err != nil {
			return false, err.Error()
		}
		_, msg := condition(got, "Synced")
		return false, "still exists: " + msg
	})
}

// deleteAll deletes the objects of the set in the reverse order of the tiers:
// first the objects that reference others, then the objects they need, then
// the parents. When a parent is deleted first, Infisical deletes the children
// with it, and some children then cannot be read any more.
func (s *set) deleteAll(t *testing.T) {
	t.Helper()
	for _, current := range []tier{childTier, dependencyTier, parentTier} {
		t.Run(string(current), func(t *testing.T) {
			for _, o := range objects {
				if o.tier() != current {
					continue
				}
				t.Run(o.testName(), func(t *testing.T) {
					t.Parallel()
					s.delete(t, o)
				})
			}
		})
	}
}

// waitFor polls cond until it returns true. It fails the test with the last
// message of cond after the timeout.
func waitFor(t *testing.T, timeout time.Duration, cond func() (bool, string)) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	var msg string
	for {
		var ok bool
		if ok, msg = cond(); ok {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out after %s: %s", timeout, msg)
		}
		time.Sleep(pollInterval)
	}
}

// condition returns the status and the message of a condition.
func condition(u *unstructured.Unstructured, conditionType string) (string, string) {
	conditions, _, _ := unstructured.NestedSlice(u.Object, "status", "conditions")
	for _, c := range conditions {
		m, ok := c.(map[string]any)
		if !ok || m["type"] != conditionType {
			continue
		}
		status, _ := m["status"].(string)
		message, _ := m["message"].(string)
		return status, message
	}
	return "", ""
}

func pave(u *unstructured.Unstructured) *fieldpath.Paved {
	return fieldpath.Pave(u.Object)
}

func fieldString(u *unstructured.Unstructured, path string) (string, error) {
	return pave(u).GetString(path)
}

// contains reports whether got holds want: objects must have all keys of want
// with matching values, lists must have the same length and matching items. A
// JSON string in got is parsed when want is not a string.
func contains(got, want any) bool {
	got, want = normalize(got), normalize(want)
	if s, ok := got.(string); ok {
		if _, wantString := want.(string); !wantString {
			var parsed any
			if json.Unmarshal([]byte(s), &parsed) != nil {
				return false
			}
			got = parsed
		}
	}
	switch w := want.(type) {
	case map[string]any:
		g, ok := got.(map[string]any)
		if !ok {
			return false
		}
		for k, v := range w {
			if !contains(g[k], v) {
				return false
			}
		}
		return true
	case []any:
		g, ok := got.([]any)
		if !ok || len(g) != len(w) {
			return false
		}
		for i := range w {
			if !contains(g[i], w[i]) {
				return false
			}
		}
		return true
	case string:
		g, ok := got.(string)
		if !ok {
			return false
		}
		// Two JSON strings match when they hold the same data.
		var gv, wv any
		if json.Unmarshal([]byte(g), &gv) == nil && json.Unmarshal([]byte(w), &wv) == nil {
			if _, isObject := wv.(map[string]any); isObject {
				return jsonString(gv) == jsonString(wv)
			}
		}
		return g == w
	default:
		return jsonString(got) == jsonString(want)
	}
}

// normalize returns v as it would be after a JSON round trip, so that numbers
// of different Go types compare equal.
func normalize(v any) any {
	raw, err := json.Marshal(v)
	if err != nil {
		return v
	}
	var out any
	if json.Unmarshal(raw, &out) != nil {
		return v
	}
	return out
}

func jsonString(v any) string {
	raw, err := json.Marshal(normalize(v))
	if err != nil {
		return fmt.Sprintf("%v", v)
	}
	return string(raw)
}

// recordCertificateSyncID appends the ID of an AwsCertificateManager sync to
// the file E2E_ACM_SYNC_IDS_FILE, when run.sh sets it. After the tests,
// run.sh deletes the ACM certificates that carry the tag InfisicalPkiSyncId
// of these syncs, in case Infisical left them.
func recordCertificateSyncID(t *testing.T, id string) {
	t.Helper()
	path := os.Getenv("E2E_ACM_SYNC_IDS_FILE")
	if path == "" {
		return
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatalf("cannot open %s: %v", path, err)
	}
	defer f.Close()
	if _, err := fmt.Fprintln(f, id); err != nil {
		t.Fatalf("cannot write %s: %v", path, err)
	}
}
