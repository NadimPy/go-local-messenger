package crypto

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"time"
)

const (
	CertFile = "certs/server.crt"
	KeyFile  = "certs/server.key"
)

func GenerateCert(certDir string) error {
	certPath := filepath.Join(certDir, CertFile)
	keyPath := filepath.Join(certDir, KeyFile)

	if _, err := os.Stat(certPath); err == nil {
		return nil
	}

	if err := os.MkdirAll(filepath.Dir(certPath), 0700); err != nil {
		return err
	}

	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return err
	}

	template := x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject: pkix.Name{
			Organization: []string{"LocalMessenger"},
		},
		NotBefore:             time.Now(),
		NotAfter:              time.Now().Add(365 * 24 * time.Hour),
		KeyUsage:              x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		IPAddresses:           []interface{}{},
		DNSNames:              []string{"localhost"},
	}

	derBytes, err := x509.CreateCertificate(rand.Reader, &template, &template, &priv.PublicKey, priv)
	if err != nil {
		return err
	}

	certOut, err := os.Create(certPath)
	if err != nil {
		return err
	}
	defer certOut.Close()
	if err := pem.Encode(certOut, &pem.Block{Type: "CERTIFICATE", Bytes: derBytes}); err != nil {
		return err
	}

	keyOut, err := os.OpenFile(keyPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	defer keyOut.Close()
	if err := pem.Encode(keyOut, &pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(priv)}); err != nil {
		return err
	}

	fmt.Printf("Generated TLS certificate: %s\n", certPath)
	return nil
}

func LoadServerCert(certDir string) (tls.Certificate, error) {
	return tls.LoadX509KeyPair(
		filepath.Join(certDir, CertFile),
		filepath.Join(certDir, KeyFile),
	)
}

func GetClientTLSConfig(certDir string) *tls.Config {
	certPath := filepath.Join(certDir, CertFile)

	certPEM, err := os.ReadFile(certPath)
	if err != nil {
		return &tls.Config{InsecureSkipVerify: true}
	}

	roots := x509.NewCertPool()
	roots.AppendCertsFromPEM(certPEM)

	return &tls.Config{
		RootCAs:            roots,
		InsecureSkipVerify: false,
	}
}
