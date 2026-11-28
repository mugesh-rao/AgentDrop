// Package crypt provides the cryptographic primitives used by storage.
package crypt

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/zeebo/blake3"
	"golang.org/x/crypto/chacha20poly1305"
	"golang.org/x/crypto/curve25519"
	"golang.org/x/crypto/nacl/box"
)

// Key is a 256-bit symmetric key.
type Key [chacha20poly1305.KeySize]byte

// DeviceKeypair contains a device's independent signing and box key pairs.
type DeviceKeypair struct {
	SigningPublicKey  ed25519.PublicKey
	SigningPrivateKey ed25519.PrivateKey
	BoxPublicKey      [32]byte
	BoxPrivateKey     [32]byte
}

// GenerateDeviceKeypair generates fresh Ed25519 and X25519 key pairs.
func GenerateDeviceKeypair() (DeviceKeypair, error) {
	signingPublic, signingPrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return DeviceKeypair{}, fmt.Errorf("generate Ed25519 key: %w", err)
	}
	boxPublic, boxPrivate, err := box.GenerateKey(rand.Reader)
	if err != nil {
		return DeviceKeypair{}, fmt.Errorf("generate X25519 key: %w", err)
	}
	return DeviceKeypair{
		SigningPublicKey:  signingPublic,
		SigningPrivateKey: signingPrivate,
		BoxPublicKey:      *boxPublic,
		BoxPrivateKey:     *boxPrivate,
	}, nil
}

// WrapKey seals a workspace or folder key to a device's X25519 public key.
// The sealed box begins with a fresh ephemeral public key.
func WrapKey(recipientPublicKey [32]byte, key Key) ([]byte, error) {
	if err := validateBoxPublicKey(recipientPublicKey[:]); err != nil {
		return nil, fmt.Errorf("invalid X25519 recipient key: %w", err)
	}
	return box.SealAnonymous(nil, key[:], &recipientPublicKey, rand.Reader)
}

// UnwrapKey opens a sealed key with the recipient device's X25519 key pair.
func UnwrapKey(recipientPublicKey, recipientPrivateKey [32]byte, wrapped []byte) (Key, error) {
	if len(wrapped) != box.AnonymousOverhead+len(Key{}) {
		return Key{}, errors.New("invalid sealed key length")
	}
	if err := validateBoxPublicKey(wrapped[:curve25519.PointSize]); err != nil {
		return Key{}, fmt.Errorf("invalid X25519 ephemeral key: %w", err)
	}
	plaintext, ok := box.OpenAnonymous(nil, wrapped, &recipientPublicKey, &recipientPrivateKey)
	if !ok {
		return Key{}, errors.New("sealed key authentication failed")
	}
	return Key(plaintext), nil
}

func validateBoxPublicKey(publicKey []byte) error {
	// NaCl box's ScalarMult accepts low-order points. X25519 checks for the
	// all-zero shared secret using any clamped scalar.
	var scalar [curve25519.ScalarSize]byte
	_, err := curve25519.X25519(scalar[:], publicKey)
	return err
}

// Encrypt returns a random 24-byte nonce followed by XChaCha20-Poly1305
// ciphertext and its authentication tag.
func Encrypt(key Key, plaintext []byte) ([]byte, error) {
	aead, err := chacha20poly1305.NewX(key[:])
	if err != nil {
		return nil, err
	}
	out := make([]byte, chacha20poly1305.NonceSizeX, chacha20poly1305.NonceSizeX+len(plaintext)+aead.Overhead())
	if _, err := rand.Read(out); err != nil {
		return nil, fmt.Errorf("generate encryption nonce: %w", err)
	}
	return aead.Seal(out, out, plaintext, nil), nil
}

// Decrypt authenticates and opens a value produced by Encrypt.
func Decrypt(key Key, ciphertext []byte) ([]byte, error) {
	if len(ciphertext) < chacha20poly1305.NonceSizeX+chacha20poly1305.Overhead {
		return nil, errors.New("encrypted data is too short")
	}
	aead, err := chacha20poly1305.NewX(key[:])
	if err != nil {
		return nil, err
	}
	nonce, body := ciphertext[:chacha20poly1305.NonceSizeX], ciphertext[chacha20poly1305.NonceSizeX:]
	return aead.Open(nil, nonce, body, nil)
}

// RemoteObjectKey returns the lowercase hex object name for a chunk in a folder.
func RemoteObjectKey(fk Key, chunkHash [32]byte) string {
	digest := deriveKey(fk, "agentdrop:remote-object-key:v1\x00", chunkHash)
	return hex.EncodeToString(digest[:])
}

// DeriveChunkKey returns the encryption key for a chunk in a folder.
func DeriveChunkKey(fk Key, chunkHash [32]byte) Key {
	return deriveKey(fk, "agentdrop:chunk-key:v1\x00", chunkHash)
}

func deriveKey(fk Key, domain string, chunkHash [32]byte) Key {
	hasher, _ := blake3.NewKeyed(fk[:]) // Key is always 32 bytes.
	hasher.WriteString(domain)
	hasher.Write(chunkHash[:])
	var digest Key
	return Key(hasher.Sum(digest[:0]))
}

// Sign computes a BLAKE3 digest of message and signs it with Ed25519.
func Sign(privateKey ed25519.PrivateKey, message []byte) ([]byte, error) {
	if len(privateKey) != ed25519.PrivateKeySize {
		return nil, errors.New("invalid Ed25519 private key length")
	}
	digest := blake3.Sum256(message)
	return ed25519.Sign(privateKey, digest[:]), nil
}

// Verify checks an Ed25519 signature over the BLAKE3 digest of message.
func Verify(publicKey ed25519.PublicKey, message, signature []byte) bool {
	if len(publicKey) != ed25519.PublicKeySize || len(signature) != ed25519.SignatureSize {
		return false
	}
	digest := blake3.Sum256(message)
	return ed25519.Verify(publicKey, digest[:], signature)
}
