// Package https puts HTTPS in front of the application's own server.
//
// Laravel for Go serves plain HTTP and keeps its server (graceful shutdown,
// ticks, background work) to itself, so this package terminates TLS on
// HTTPS_PORT and forwards each request to that server on loopback, adding
// X-Forwarded-For, -Host and -Proto. bootstrap trusts those headers only from
// loopback, so r.IsSecure() is true and cookies come out Secure.
package https

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"go.laravel.com/config"
)

// Start listens on HTTPS_PORT when it is set, and returns at once; the
// listener lives as long as the process. Without HTTPS_PORT it does nothing.
func Start() error {
	root := config.Root()
	env := config.ReadEnv(root)
	if err := env.Err(); err != nil {
		return err
	}

	port := env.String("HTTPS_PORT", "")
	if port == "" {
		return nil
	}
	// On macOS an unprivileged process may bind a port below 1024 only on every
	// interface, not on 127.0.0.1, so the default listens everywhere.
	addr := net.JoinHostPort(env.String("HTTPS_HOST", ""), port)
	upstream := net.JoinHostPort(env.String("SERVER_HOST", "127.0.0.1"), strconv.Itoa(env.Int("SERVER_PORT", 8000)))
	certFile := filepath.Join(root, env.String("HTTPS_CERT", "storage/certs/localhost.crt"))
	keyFile := filepath.Join(root, env.String("HTTPS_KEY", "storage/certs/localhost.key"))

	if err := ensureSelfSigned(certFile, keyFile); err != nil {
		return fmt.Errorf("https: %w", err)
	}
	pair, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil {
		return fmt.Errorf("https: %w", err)
	}

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("https: %w (los puertos menores a 1024 en una IP concreta piden sudo)", err)
	}

	target := &url.URL{Scheme: "http", Host: upstream}
	server := &http.Server{
		Handler: &httputil.ReverseProxy{
			Rewrite: func(r *httputil.ProxyRequest) {
				r.SetURL(target)
				r.Out.Host = r.In.Host
				r.SetXForwarded()
			},
		},
		TLSConfig:         &tls.Config{Certificates: []tls.Certificate{pair}, MinVersion: tls.VersionTLS12},
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}

	go func() {
		if err := server.ServeTLS(listener, "", ""); !errors.Is(err, http.ErrServerClosed) {
			slog.Error("https: el servidor se detuvo", "error", err)
			os.Exit(1)
		}
	}()

	fmt.Printf("HTTPS en https://localhost%s → http://%s\n", portSuffix(port), upstream)
	return nil
}

func portSuffix(port string) string {
	if port == "443" {
		return ""
	}
	return ":" + port
}

// ensureSelfSigned writes a self-signed certificate for localhost when
// certFile doesn't exist yet. Browsers warn about it until you trust it.
func ensureSelfSigned(certFile, keyFile string) error {
	if _, err := os.Stat(certFile); err == nil {
		return nil
	}

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return err
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return err
	}
	template := &x509.Certificate{
		SerialNumber:          serial,
		Subject:               pkix.Name{CommonName: "localhost", Organization: []string{"Desarrollo local"}},
		DNSNames:              []string{"localhost"},
		IPAddresses:           []net.IP{net.IPv4(127, 0, 0, 1), net.IPv6loopback},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().AddDate(1, 0, 0),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		IsCA:                  true,
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		return err
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(certFile), 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(keyFile), 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(keyFile, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER}), 0o600); err != nil {
		return err
	}
	if err := os.WriteFile(certFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o644); err != nil {
		return err
	}

	fmt.Printf("Certificado autofirmado creado en %s\n", certFile)
	return nil
}
