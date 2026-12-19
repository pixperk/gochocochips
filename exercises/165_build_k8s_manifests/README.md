# 165 · Build: Kubernetes manifests for a Raft cluster  `[raft]` `[build]`

The last exercise. Deploy chocodb as a 3-node Raft cluster on Kubernetes.
Write all objects in one file, `chocodb.yaml`, separated by `---`.
Tests check each object for the settings that matter for a consensus
system, one subtest each. (They read the YAML as text, so keep the usual
`key: value` formatting with two-space indentation.)

Try it for real with kind or minikube once the tests pass:

```sh
kind create cluster
docker build -f exercises/164_build_dockerfile/Dockerfile -t chocodb:0.1.0 .
kind load docker-image chocodb:0.1.0
kubectl apply -f exercises/165_build_k8s_manifests/chocodb.yaml
kubectl get pods -w
```

## 1. Headless Service `chocodb-headless`

- `kind: Service`, `metadata.name: chocodb-headless`
- `clusterIP: None` (headless: DNS returns each pod, giving the stable
  names from exercise 163)
- `publishNotReadyAddresses: true`. **Important for Raft:** pods are not
  ready until they have joined the cluster, but they cannot join if their
  peers' DNS names do not resolve until they are ready. Chicken and egg.
  etcd's Kubernetes manifests set this too.
- ports named `client` (2379) and `peer` (2380)
- `selector` with label `app: chocodb`

## 2. StatefulSet `chocodb`

- `kind: StatefulSet`, `metadata.name: chocodb`
- `serviceName: chocodb-headless`, `replicas: 3` (odd! exercise 010)
- `podManagementPolicy: Parallel`: start all members at once so they can
  elect a leader, instead of waiting for each pod to be ready in turn
- pod labels `app: chocodb` matching the Service selector
- container image `chocodb:0.1.0` (any pinned tag, never `latest`)
- env `POD_NAME` from the downward API:
  ```yaml
  - name: POD_NAME
    valueFrom:
      fieldRef:
        fieldPath: metadata.name
  ```
- `readinessProbe` on `/readyz` and `livenessProbe` on `/livez`
  (exercise 162), both `httpGet` on port 2379
- `resources` with both `requests` and `limits`
- pod `securityContext` with `runAsNonRoot: true`, `runAsUser: 65532`
  (matching exercise 164's numeric USER) and `fsGroup: 65532`, so the
  non-root process can write to its persistent volume (a freshly
  provisioned volume is owned by root otherwise)
- `terminationGracePeriodSeconds` set explicitly (time to drain and to
  hand off leadership)
- `volumeClaimTemplates` so each member keeps its Raft log on its own
  persistent volume across restarts

## 3. PodDisruptionBudget `chocodb`

- `kind: PodDisruptionBudget`, `apiVersion: policy/v1`
- `maxUnavailable: 1` (or `minAvailable: 2`): a node drain may take down
  at most one member at a time, so the cluster never loses quorum during
  routine maintenance
- `selector.matchLabels` with `app: chocodb`

## Done when

All tests pass. Then go break it on purpose: `kubectl delete pod
chocodb-0` and watch the cluster heal itself.
