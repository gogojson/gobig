// Package keystore provides support for managing keys.
package keystore

import (
	"crypto/rsa"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"strings"

	"github.com/golang-jwt/jwt/v4"
)

// KeyStore represents a store for managing keys.
type KeyStore struct {
	store map[string]*rsa.PrivateKey
}

// New constructs an empty KeyStore ready for use.
func New() *KeyStore {
	return &KeyStore{
		store: make(map[string]*rsa.PrivateKey),
	}
}

// LoadKey loads a key from the specified file.
func (ks *KeyStore) LoadKey(filesystem fs.FS, keyID string, fileName string) error {
	file, err := filesystem.Open(fileName)
	if err != nil {
		return fmt.Errorf("opening key file: %w", err)
	}
	defer file.Close()

	keyPEM, err := io.ReadAll(file)
	if err != nil {
		return fmt.Errorf("reading auth private key: %w", err)
	}

	privateKey, err := jwt.ParseRSAPrivateKeyFromPEM(keyPEM)
	if err != nil {
		return fmt.Errorf("parsing auth private key: %w", err)
	}

	ks.store[keyID] = privateKey

	return nil
}

// PrivateKey returns the private key by keyID.
func (ks *KeyStore) PrivateKey(keyID string) (*rsa.PrivateKey, error) {
	privateKey, found := ks.store[keyID]
	if !found {
		return nil, errors.New("keyID not found")
	}

	return privateKey, nil
}

// PublicKey returns the public key by keyID.
func (ks *KeyStore) PublicKey(keyID string) (*rsa.PublicKey, error) {
	privateKey, found := ks.store[keyID]
	if !found {
		return nil, errors.New("keyID not found")
	}

	return &privateKey.PublicKey, nil
}