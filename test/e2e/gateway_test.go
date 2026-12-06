//go:build e2e

/*
Copyright 2026 Infisical Inc.
*/

package e2e

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

const (
	// serverNamespace is the namespace of the servers of test/e2e/servers.yaml
	// and of the gateways of the tests.
	serverNamespace = "e2e-servers"
	// postgresHost, mongodbHost, sshHost and vaultURL are the addresses of the
	// servers of test/e2e/servers.yaml.
	postgresHost = "postgres." + serverNamespace + ".svc.cluster.local"
	mongodbHost  = "mongodb." + serverNamespace + ".svc.cluster.local"
	sshHost      = "ssh." + serverNamespace + ".svc.cluster.local"
	vaultURL     = "http://vault." + serverNamespace + ".svc.cluster.local:8200"
	// serverCredentialsSecret is the Secret with the passwords of the servers,
	// which run.sh generates for each run.
	serverCredentialsSecret = "server-credentials"
	// kubernetesURL is the Kubernetes API of the test cluster, and
	// kubernetesTokenSecret the Secret with the token and the CA certificate
	// of the service account of test/e2e/servers.yaml.
	kubernetesURL         = "https://kubernetes.default.svc"
	kubernetesTokenSecret = "infisical-e2e-token"

	// gatewayImage is the Infisical CLI, which runs the gateway.
	gatewayImage = "infisical/cli:0.44.6"
	// gatewayReachable is the log line of a gateway that Infisical reached
	// through the relay.
	gatewayReachable = "Gateway is reachable by Infisical"
	// gatewayConfigDir is where the gateway saves its access token.
	gatewayConfigDir = "/etc/infisical/gateways"
	// gatewayTimeout is how long a gateway may take to enroll and connect.
	gatewayTimeout = 5 * time.Minute
	// enrollmentTokenKey is the key of the token in the connection Secret of
	// the EnrollmentToken.
	enrollmentTokenKey = "attribute.token"
)

// needsGateway reports whether an object of the test connects through the
// gateway of the test.
func needsGateway() bool {
	return slices.ContainsFunc(objects, func(o object) bool { return o.gateway })
}

// gatewayName returns the name of the Deployment, and of its Secret, that run
// the gateway of the set.
func (s *set) gatewayName() string {
	return s.prefix + "-gateway"
}

// startGateway runs the gateway of the set in the cluster, so that Infisical
// can reach the servers of test/e2e/servers.yaml: the Infisical CLI enrolls
// with the token of the EnrollmentToken and connects to a relay of Infisical.
// It waits until Infisical reached the gateway. The gateway keeps running
// until run.sh deletes the cluster, so that its logs are in the diagnostics of
// a failed run.
func (s *set) startGateway(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	gatewayObject, gatewayTested := findObject("gateway")
	_, tokenTested := findObject("gatewayenrollmenttoken")
	if !gatewayTested || !tokenTested {
		t.Fatal("the objects marked gateway need the Gateway and the EnrollmentToken: when E2E_SKIP_GROUPS has gateway, it needs pam and dynamicsecret too")
	}
	gateway, err := s.get(ctx, gatewayObject)
	if err != nil {
		t.Fatalf("cannot get the Gateway: %v", err)
	}
	if s.gatewayID, err = fieldString(gateway, "status.atProvider.id"); err != nil || s.gatewayID == "" {
		t.Fatalf("the Gateway reports no status.atProvider.id: %v", err)
	}
	// Kubernetes fills in the token Secret of the service account
	// asynchronously. The passwords of the servers are already there.
	waitFor(t, time.Minute, func() (bool, string) {
		if err := s.readServerCredentials(ctx); err != nil {
			return false, err.Error()
		}
		return true, ""
	})
	gatewayName, err := fieldString(gateway, "status.atProvider.name")
	if err != nil || gatewayName == "" {
		t.Fatalf("the Gateway reports no status.atProvider.name: %v", err)
	}

	connection := &corev1.Secret{}
	connectionName := types.NamespacedName{Namespace: s.secretNamespace(), Name: s.prefix + "-gateway-enrollment-token"}
	if err := kube.Get(ctx, connectionName, connection); err != nil {
		t.Fatalf("cannot get the connection Secret of the EnrollmentToken: %v", err)
	}
	token := string(connection.Data[enrollmentTokenKey])
	if token == "" {
		keys := make([]string, 0, len(connection.Data))
		for key := range connection.Data {
			keys = append(keys, key)
		}
		t.Fatalf("the connection Secret of the EnrollmentToken has no %q, only %v", enrollmentTokenKey, keys)
	}

	labels := map[string]string{"app": s.gatewayName(), runLabel: settings.runID}
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: s.gatewayName(), Namespace: serverNamespace, Labels: labels},
		StringData: map[string]string{"token": token, "domain": settings.infisicalHost},
	}
	if err := kube.Create(ctx, secret); err != nil {
		t.Fatalf("cannot create the Secret of the gateway: %v", err)
	}
	fromSecret := func(key string) *corev1.EnvVarSource {
		return &corev1.EnvVarSource{SecretKeyRef: &corev1.SecretKeySelector{
			LocalObjectReference: corev1.LocalObjectReference{Name: s.gatewayName()},
			Key:                  key,
		}}
	}
	replicas := int32(1)
	deployment := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: s.gatewayName(), Namespace: serverNamespace, Labels: labels},
		Spec: appsv1.DeploymentSpec{
			Replicas: &replicas,
			Selector: &metav1.LabelSelector{MatchLabels: map[string]string{"app": s.gatewayName()}},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{Labels: labels},
				Spec: corev1.PodSpec{Containers: []corev1.Container{{
					Name:  "gateway",
					Image: gatewayImage,
					Args: []string{
						"gateway", "start", gatewayName,
						"--enroll-method=token",
						"--token=$(ENROLLMENT_TOKEN)",
						"--domain=$(INFISICAL_DOMAIN)",
					},
					Env: []corev1.EnvVar{
						{Name: "ENROLLMENT_TOKEN", ValueFrom: fromSecret("token")},
						{Name: "INFISICAL_DOMAIN", ValueFrom: fromSecret("domain")},
					},
					// The gateway saves its access token here when it
					// enrolls. The enrollment token only works once, so a
					// restarted container needs the saved access token.
					VolumeMounts: []corev1.VolumeMount{{Name: "config", MountPath: gatewayConfigDir}},
				}},
					Volumes: []corev1.Volume{{Name: "config", VolumeSource: corev1.VolumeSource{EmptyDir: &corev1.EmptyDirVolumeSource{}}}},
				},
			},
		},
	}
	if err := kube.Create(ctx, deployment); err != nil {
		t.Fatalf("cannot create the Deployment of the gateway: %v", err)
	}
	t.Logf("started the gateway %s for the Gateway %s", s.gatewayName(), s.gatewayID)
	waitFor(t, gatewayTimeout, func() (bool, string) {
		logs, err := s.gatewayLogs(ctx)
		if err != nil {
			return false, err.Error()
		}
		return strings.Contains(logs, gatewayReachable), "the gateway is not reachable yet: " + lastLines(logs, 5)
	})
}

// readServerCredentials reads the passwords of the servers of
// test/e2e/servers.yaml, and the token and the CA certificate of its service
// account, which Infisical uses for the Kubernetes API of the test cluster.
func (s *set) readServerCredentials(ctx context.Context) error {
	credentials := &corev1.Secret{}
	if err := kube.Get(ctx, types.NamespacedName{Namespace: serverNamespace, Name: serverCredentialsSecret}, credentials); err != nil {
		return fmt.Errorf("cannot get the passwords of the servers of servers.yaml: %w", err)
	}
	s.postgresPassword = string(credentials.Data["postgres-password"])
	s.mongodbPassword = string(credentials.Data["mongodb-password"])
	s.sshPassword = string(credentials.Data["ssh-password"])
	s.vaultToken = string(credentials.Data["vault-token"])
	if s.postgresPassword == "" || s.mongodbPassword == "" || s.sshPassword == "" || s.vaultToken == "" {
		return fmt.Errorf("the Secret %s/%s has no postgres-password, mongodb-password, ssh-password or vault-token", serverNamespace, serverCredentialsSecret)
	}
	secret := &corev1.Secret{}
	if err := kube.Get(ctx, types.NamespacedName{Namespace: serverNamespace, Name: kubernetesTokenSecret}, secret); err != nil {
		return fmt.Errorf("cannot get the token of the service account of servers.yaml: %w", err)
	}
	s.kubernetesToken, s.kubernetesCA = string(secret.Data["token"]), string(secret.Data["ca.crt"])
	if s.kubernetesToken == "" || s.kubernetesCA == "" {
		return fmt.Errorf("the Secret %s/%s has no token or ca.crt", serverNamespace, kubernetesTokenSecret)
	}
	return nil
}

// gatewayLogs returns the logs of the pod of the gateway of the set.
func (s *set) gatewayLogs(ctx context.Context) (string, error) {
	pods := &corev1.PodList{}
	if err := kube.List(ctx, pods, client.InNamespace(serverNamespace), client.MatchingLabels{"app": s.gatewayName()}); err != nil {
		return "", err
	}
	if len(pods.Items) == 0 {
		return "", errNoGatewayPod
	}
	raw, err := clientset.CoreV1().Pods(serverNamespace).GetLogs(pods.Items[0].Name, &corev1.PodLogOptions{}).DoRaw(ctx)
	return string(raw), err
}

// lastLines returns the last n lines of text.
func lastLines(text string, n int) string {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, " | ")
}

var errNoGatewayPod = errors.New("the gateway has no pod yet")
