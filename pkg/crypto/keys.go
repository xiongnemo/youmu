package crypto

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"os"
)

var (
	ErrInvalidPEM      = errors.New("crypto: invalid PEM block")
	ErrNotRSAPublicKey = errors.New("crypto: not an RSA public key")
	ErrNotRSAPrivateKey = errors.New("crypto: not an RSA private key")
)

// GenerateKeyPair generates a new RSA-2048 key pair.
func GenerateKeyPair() (*rsa.PrivateKey, error) {
	return rsa.GenerateKey(rand.Reader, 2048)
}

// MarshalPublicKeyPEM encodes an RSA public key to PEM format.
func MarshalPublicKeyPEM(pub *rsa.PublicKey) ([]byte, error) {
	b, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		return nil, err
	}
	return pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: b}), nil
}

// MarshalPrivateKeyPEM encodes an RSA private key to PEM format.
func MarshalPrivateKeyPEM(priv *rsa.PrivateKey) ([]byte, error) {
	b, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		return nil, err
	}
	return pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: b}), nil
}

// ParsePublicKeyPEM decodes a PEM-encoded RSA public key.
func ParsePublicKeyPEM(pemBytes []byte) (*rsa.PublicKey, error) {
	block, _ := pem.Decode(pemBytes)
	if block == nil {
		return nil, ErrInvalidPEM
	}
	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	rsaPub, ok := pub.(*rsa.PublicKey)
	if !ok {
		return nil, ErrNotRSAPublicKey
	}
	return rsaPub, nil
}

// ParsePrivateKeyPEM decodes a PEM-encoded RSA private key.
func ParsePrivateKeyPEM(pemBytes []byte) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode(pemBytes)
	if block == nil {
		return nil, ErrInvalidPEM
	}
	priv, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	rsaPriv, ok := priv.(*rsa.PrivateKey)
	if !ok {
		return nil, ErrNotRSAPrivateKey
	}
	return rsaPriv, nil
}

// SaveKeyPair saves the key pair to PEM files.
func SaveKeyPair(priv *rsa.PrivateKey, pubPath, privPath string) error {
	pubPEM, err := MarshalPublicKeyPEM(&priv.PublicKey)
	if err != nil {
		return err
	}
	privPEM, err := MarshalPrivateKeyPEM(priv)
	if err != nil {
		return err
	}
	if err := os.WriteFile(pubPath, pubPEM, 0600); err != nil {
		return err
	}
	return os.WriteFile(privPath, privPEM, 0600)
}

// LoadKeyPair loads a key pair from PEM files.
func LoadKeyPair(privPath string) (*rsa.PrivateKey, error) {
	data, err := os.ReadFile(privPath)
	if err != nil {
		return nil, err
	}
	return ParsePrivateKeyPEM(data)
}
