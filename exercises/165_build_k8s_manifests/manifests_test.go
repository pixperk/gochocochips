package manifests

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func docs(t *testing.T) map[string]string {
	t.Helper()
	b, err := os.ReadFile("chocodb.yaml")
	if err != nil {
		t.Fatalf("read chocodb.yaml: %v", err)
	}
	out := map[string]string{}
	for _, d := range regexp.MustCompile(`(?m)^---\s*$`).Split(string(b), -1) {
		if m := regexp.MustCompile(`(?m)^kind:\s*(\w+)`).FindStringSubmatch(d); m != nil {
			out[m[1]] = d
		}
	}
	return out
}

func has(t *testing.T, doc, what, pattern string) {
	t.Helper()
	if !regexp.MustCompile(`(?m)` + pattern).MatchString(doc) {
		t.Errorf("missing %s", what)
	}
}

func need(t *testing.T, d map[string]string, kind string) string {
	t.Helper()
	doc, ok := d[kind]
	if !ok {
		t.Fatalf("no %s found (each object needs a top-level kind: line)", kind)
	}
	return doc
}

func TestHeadlessService(t *testing.T) {
	d := docs(t)
	t.Run("headless with stable DNS", func(t *testing.T) {
		svc := need(t, d, "Service")
		has(t, svc, "metadata.name chocodb-headless", `^\s+name:\s*chocodb-headless\s*$`)
		has(t, svc, "clusterIP: None", `^\s+clusterIP:\s*None\s*$`)
	})
	t.Run("publishes not-ready addresses", func(t *testing.T) {
		has(t, need(t, d, "Service"), "publishNotReadyAddresses: true", `^\s+publishNotReadyAddresses:\s*true\s*$`)
	})
	t.Run("client and peer ports", func(t *testing.T) {
		svc := need(t, d, "Service")
		has(t, svc, "port 2379", `port:\s*2379`)
		has(t, svc, "port 2380", `port:\s*2380`)
		has(t, svc, "selector app: chocodb", `app:\s*chocodb`)
	})
}

func TestStatefulSet(t *testing.T) {
	d := docs(t)
	t.Run("identity and size", func(t *testing.T) {
		ss := need(t, d, "StatefulSet")
		has(t, ss, "metadata.name chocodb", `^\s+name:\s*chocodb\s*$`)
		has(t, ss, "serviceName: chocodb-headless", `^\s+serviceName:\s*chocodb-headless\s*$`)
		has(t, ss, "replicas: 3", `^\s+replicas:\s*3\s*$`)
	})
	t.Run("parallel pod management", func(t *testing.T) {
		has(t, need(t, d, "StatefulSet"), "podManagementPolicy: Parallel", `^\s+podManagementPolicy:\s*Parallel\s*$`)
	})
	t.Run("pinned image", func(t *testing.T) {
		ss := need(t, d, "StatefulSet")
		m := regexp.MustCompile(`(?m)^\s+image:\s*(\S+)`).FindStringSubmatch(ss)
		if m == nil || !strings.Contains(m[1], ":") || strings.HasSuffix(m[1], ":latest") {
			t.Fatalf("image must be pinned to a tag that is not latest, got %v", m)
		}
	})
	t.Run("pod name from downward API", func(t *testing.T) {
		ss := need(t, d, "StatefulSet")
		has(t, ss, "env POD_NAME", `name:\s*POD_NAME`)
		has(t, ss, "fieldPath: metadata.name", `fieldPath:\s*metadata\.name`)
	})
	t.Run("probes", func(t *testing.T) {
		ss := need(t, d, "StatefulSet")
		has(t, ss, "readinessProbe", `^\s+readinessProbe:`)
		has(t, ss, "livenessProbe", `^\s+livenessProbe:`)
		has(t, ss, "/readyz path", `path:\s*/readyz`)
		has(t, ss, "/livez path", `path:\s*/livez`)
	})
	t.Run("resources", func(t *testing.T) {
		ss := need(t, d, "StatefulSet")
		has(t, ss, "resources.requests", `^\s+requests:`)
		has(t, ss, "resources.limits", `^\s+limits:`)
	})
	t.Run("security and shutdown", func(t *testing.T) {
		ss := need(t, d, "StatefulSet")
		has(t, ss, "runAsNonRoot: true", `runAsNonRoot:\s*true`)
		has(t, ss, "numeric runAsUser", `runAsUser:\s*[1-9]\d*`)
		has(t, ss, "fsGroup so the volume is writable", `fsGroup:\s*\d+`)
		has(t, ss, "terminationGracePeriodSeconds", `terminationGracePeriodSeconds:\s*\d+`)
	})
	t.Run("persistent volume per member", func(t *testing.T) {
		ss := need(t, d, "StatefulSet")
		has(t, ss, "volumeClaimTemplates", `^\s+volumeClaimTemplates:`)
		has(t, ss, "a volumeMount", `^\s+volumeMounts:`)
	})
}

func TestPDB(t *testing.T) {
	d := docs(t)
	t.Run("keeps quorum during drains", func(t *testing.T) {
		pdb := need(t, d, "PodDisruptionBudget")
		has(t, pdb, "apiVersion: policy/v1", `^apiVersion:\s*policy/v1\s*$`)
		if !regexp.MustCompile(`(?m)^\s+(maxUnavailable:\s*1|minAvailable:\s*2)\s*$`).MatchString(pdb) {
			t.Error("want maxUnavailable: 1 or minAvailable: 2")
		}
		has(t, pdb, "selector app: chocodb", `app:\s*chocodb`)
	})
}
