package crypto

import (
	"crypto/rand"
	"crypto/rsa"
)

// RSAEncrypt encrypts data with an RSA public key using PKCS1v15.
// Used by the youmu to encrypt the initial metadata (containing the AES key).
func RSAEncrypt(pub *rsa.PublicKey, data []byte) ([]byte, error) {
	return rsa.EncryptPKCS1v15(rand.Reader, pub, data)
}

// RSADecrypt decrypts data with an RSA private key using PKCS1v15.
// Used by the server to decrypt the initial metadata from the youmu.
func RSADecrypt(priv *rsa.PrivateKey, ciphertext []byte) ([]byte, error) {
	return rsa.DecryptPKCS1v15(rand.Reader, priv, ciphertext)
}
