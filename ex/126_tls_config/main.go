// TLS in Go is mostly secure by default, until someone "fixes" an error by
// setting InsecureSkipVerify: true. That disables certificate checking:
// anyone on the network path can impersonate the server. Linters flag it,
// reviewers should too.
//
// The right fix for "x509: certificate signed by unknown authority" is to
// TRUST THE RIGHT CA, the way etcd peers and Kubernetes components trust
// a cluster CA: put it in RootCAs.
//
//	pool := x509.NewCertPool()
//	pool.AddCert(caCert)            // or pool.AppendCertsFromPEM(pemBytes)
//	cfg := &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}
//
// httptest.NewTLSServer gives us a server with its own self-signed cert.
package main

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
)

func main() {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "hello over %s", tlsName(r.TLS.Version))
	}))
	defer srv.Close()

	// 1. A client that trusts nothing special fails, as it should.
	_, err := http.Get(srv.URL)
	fmt.Println("default client rejects unknown CA:", err != nil && strings.Contains(err.Error(), "certificate"))

	// 2. Trust exactly this server's CA. No skipping verification.
	pool := x509.NewCertPool()
	pool.AddCert(srv.Certificate())
	client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{
		«RootCAs:    pool,¦InsecureSkipVerify: true,»
		MinVersion: «tls.VersionTLS12¦tls.VersionTLS10»,
	}}}
	resp, err := client.Get(srv.URL)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	fmt.Println(string(b))
	cfg := client.Transport.(*http.Transport).TLSClientConfig
	fmt.Println("verifies certificates:", !cfg.InsecureSkipVerify, "| TLS 1.0/1.1 refused:", cfg.MinVersion >= tls.VersionTLS12)
}

func tlsName(v uint16) string {
	switch v {
	case tls.VersionTLS13:
		return "TLS 1.3"
	case tls.VersionTLS12:
		return "TLS 1.2"
	}
	return "old TLS"
}
