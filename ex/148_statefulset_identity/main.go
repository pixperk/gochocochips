// Raft needs STABLE identities: node 2 must stay node 2 across restarts,
// with the same disk. That is what a Kubernetes StatefulSet gives you:
//
//	pods:         chocodb-0, chocodb-1, chocodb-2   (stable names, ordinal suffix)
//	headless svc: chocodb-headless (clusterIP: None) gives each pod a DNS name:
//	              chocodb-1.chocodb-headless.<namespace>.svc.cluster.local
//	volumes:      volumeClaimTemplates -> one PersistentVolume per pod, reattached on restart
//
// etcd's official Kubernetes setup derives member names and peer URLs
// exactly like this. The pod learns its own name from the downward API
// (env POD_NAME from metadata.name) and the namespace likewise.
package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

var ErrNotStatefulSet = errors.New("pod name has no ordinal suffix")

// ordinal extracts 2 from "chocodb-2".
func ordinal(podName string) (string, int, error) {
	i := strings.«LastIndex(podName, "-")¦???»
	if i < 0 {
		return "", 0, ErrNotStatefulSet
	}
	n, err := strconv.Atoi(podName[i+1:])
	if err != nil || n < 0 {
		return "", 0, fmt.Errorf("%w: %q", ErrNotStatefulSet, podName)
	}
	return podName[:i], n, nil
}

// peers lists the raft peer addresses for a StatefulSet of `replicas` pods.
func peers(set, service, namespace string, replicas, port int) []string {
	out := make([]string, 0, replicas)
	for i := range replicas {
		out = append(out, fmt.Sprintf(«"%s-%d.%s.%s.svc.cluster.local:%d", set, i, service, namespace, port¦"???"»))
	}
	return out
}

func main() {
	for _, pod := range []string{"chocodb-2", "my-db-cluster-10", "standalone", "chocodb-x"} {
		set, id, err := ordinal(pod)
		if err != nil {
			fmt.Println(pod, "->", err)
			continue
		}
		fmt.Printf("%s -> set=%s node id=%d\n", pod, set, id)
	}
	for _, p := range peers("chocodb", "chocodb-headless", "prod", 3, 2380) {
		fmt.Println(p)
	}
}
