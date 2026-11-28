package crypt

import (
	"bytes"
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"testing"

	"github.com/zeebo/blake3"
	"golang.org/x/crypto/chacha20poly1305"
	"golang.org/x/crypto/nacl/box"
)

func TestGenerateDeviceKeypair(t *testing.T) {
	keys := deviceKeys(t)
	if len(keys.SigningPublicKey) != ed25519.PublicKeySize || len(keys.SigningPrivateKey) != ed25519.PrivateKeySize {
		t.Fatal("invalid Ed25519 key lengths")
	}
	if !keys.SigningPublicKey.Equal(keys.SigningPrivateKey.Public()) {
		t.Fatal("Ed25519 public and private keys do not match")
	}
	private, err := ecdh.X25519().NewPrivateKey(keys.BoxPrivateKey[:])
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(private.PublicKey().Bytes(), keys.BoxPublicKey[:]) {
		t.Fatal("X25519 public and private keys do not match")
	}
	other := deviceKeys(t)
	if keys.SigningPublicKey.Equal(other.SigningPublicKey) || keys.BoxPublicKey == other.BoxPublicKey {
		t.Fatal("device key generation reused a key")
	}
}

func TestWrapKey(t *testing.T) {
	device := deviceKeys(t)
	key := Key{1, 2, 3, 0, 4}
	wrapped := wrap(t, device, key)
	again := wrap(t, device, key)
	if len(wrapped) != box.AnonymousOverhead+len(key) {
		t.Fatalf("got %d bytes in sealed box", len(wrapped))
	}
	if bytes.Equal(wrapped[:32], again[:32]) {
		t.Fatal("sealed boxes reused the ephemeral key")
	}
	for _, sealed := range [][]byte{wrapped, again} {
		got, err := UnwrapKey(device.BoxPublicKey, device.BoxPrivateKey, sealed)
		if err != nil || got != key {
			t.Fatalf("UnwrapKey failed to recover the key: %v", err)
		}
	}
	plaintext, ok := box.OpenAnonymous(nil, wrapped, &device.BoxPublicKey, &device.BoxPrivateKey)
	if !ok || !bytes.Equal(plaintext, key[:]) {
		t.Fatal("NaCl could not open the sealed box")
	}
	sealed, err := box.SealAnonymous(nil, key[:], &device.BoxPublicKey, rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := UnwrapKey(device.BoxPublicKey, device.BoxPrivateKey, sealed); err != nil || got != key {
		t.Fatalf("UnwrapKey failed to open the NaCl sealed box: %v", err)
	}
}

func TestWrapAndUnwrapRejectInvalidInput(t *testing.T) {
	device, other := deviceKeys(t), deviceKeys(t)
	key := Key{1}
	wrapped := wrap(t, device, key)
	if _, err := WrapKey([32]byte{}, key); err == nil {
		t.Error("WrapKey accepted a low-order recipient point")
	}
	if _, err := UnwrapKey(other.BoxPublicKey, other.BoxPrivateKey, wrapped); err == nil {
		t.Error("UnwrapKey accepted a different recipient")
	}
	if _, err := UnwrapKey(device.BoxPublicKey, other.BoxPrivateKey, wrapped); err == nil {
		t.Error("UnwrapKey accepted a mismatched keypair")
	}
	tampered := bytes.Clone(wrapped)
	tampered[len(tampered)-1] ^= 1
	lowOrder := bytes.Clone(wrapped)
	clear(lowOrder[:32])
	for _, test := range []struct {
		name   string
		sealed []byte
	}{
		{"empty", nil},
		{"truncated", wrapped[:len(wrapped)-1]},
		{"appended", append(bytes.Clone(wrapped), 0)},
		{"tampered", tampered},
		{"low-order ephemeral key", lowOrder},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got, err := UnwrapKey(device.BoxPublicKey, device.BoxPrivateKey, test.sealed); err == nil || got != (Key{}) {
				t.Fatal("UnwrapKey accepted invalid ciphertext or returned key material on error")
			}
		})
	}
}

func TestEncryptAndDecrypt(t *testing.T) {
	folderKey := Key{1, 3, 5, 7}
	chunk := bytes.Repeat([]byte{0xff, 0x00}, 2*1024*1024)
	for _, test := range []struct {
		name string
		data []byte
		key  Key
	}{
		{"empty", nil, folderKey},
		{"operation", []byte("{\"type\":\"rename\",\"path\":\"notes.md\"}"), folderKey},
		{"chunk", chunk, DeriveChunkKey(folderKey, blake3.Sum256(chunk))},
	} {
		t.Run(test.name, func(t *testing.T) {
			first, err := Encrypt(test.key, test.data)
			if err != nil {
				t.Fatal(err)
			}
			second, err := Encrypt(test.key, test.data)
			if err != nil {
				t.Fatal(err)
			}
			const nonceSize = 24
			if got, want := len(first), nonceSize+chacha20poly1305.Overhead+len(test.data); got != want {
				t.Fatalf("ciphertext length is %d, want %d", got, want)
			}
			if bytes.Equal(first[:nonceSize], second[:nonceSize]) {
				t.Fatal("encryption reused a nonce")
			}

			got, err := Decrypt(test.key, first)
			if err != nil || !bytes.Equal(got, test.data) {
				t.Fatalf("Decrypt did not recover plaintext: %v", err)
			}
			aead, err := chacha20poly1305.NewX(test.key[:])
			if err != nil {
				t.Fatal(err)
			}
			got, err = aead.Open(nil, first[:nonceSize], first[nonceSize:], nil)
			if err != nil || !bytes.Equal(got, test.data) {
				t.Fatalf("XChaCha20-Poly1305 could not open the ciphertext: %v", err)
			}
		})
	}
}

func TestDecryptRejectsInvalidInput(t *testing.T) {
	key := Key{1}
	ciphertext, err := Encrypt(key, []byte("secret"))
	if err != nil {
		t.Fatal(err)
	}
	if got, err := Decrypt(Key{2}, ciphertext); err == nil || got != nil {
		t.Fatal("Decrypt accepted the wrong key or returned unauthenticated data")
	}
	for _, length := range []int{0, 23, 39, len(ciphertext) - 1} {
		if got, err := Decrypt(key, ciphertext[:length]); err == nil || got != nil {
			t.Errorf("Decrypt accepted %d truncated bytes or returned unauthenticated data", length)
		}
	}
	for _, index := range []int{0, chacha20poly1305.NonceSizeX, len(ciphertext) - 1} {
		tampered := bytes.Clone(ciphertext)
		tampered[index] ^= 1
		if got, err := Decrypt(key, tampered); err == nil || got != nil {
			t.Errorf("Decrypt accepted byte %d tampering or returned unauthenticated data", index)
		}
	}
}

func TestChunkKeyDerivation(t *testing.T) {
	folderKey := Key{1, 2, 3}
	chunkHash := blake3.Sum256([]byte("chunk"))
	objectKey := RemoteObjectKey(folderKey, chunkHash)
	chunkKey := DeriveChunkKey(folderKey, chunkHash)
	for _, test := range []struct {
		domain string
		got    string
	}{
		{"agentdrop:remote-object-key:v1\x00", objectKey},
		{"agentdrop:chunk-key:v1\x00", hex.EncodeToString(chunkKey[:])},
	} {
		h, err := blake3.NewKeyed(folderKey[:])
		if err != nil {
			t.Fatal(err)
		}
		h.Write(append([]byte(test.domain), chunkHash[:]...))
		if want := hex.EncodeToString(h.Sum(nil)); test.got != want {
			t.Errorf("got %s for %q, want %s", test.got, test.domain, want)
		}
	}
	if objectKey == hex.EncodeToString(chunkKey[:]) {
		t.Fatal("remote object name exposes the encryption key")
	}
	if objectKey != RemoteObjectKey(folderKey, chunkHash) || chunkKey != DeriveChunkKey(folderKey, chunkHash) {
		t.Fatal("derivation changed for identical input")
	}
	otherFolder := Key{4}
	otherChunk := blake3.Sum256([]byte("other chunk"))
	if objectKey == RemoteObjectKey(otherFolder, chunkHash) || chunkKey == DeriveChunkKey(otherFolder, chunkHash) {
		t.Error("derivation ignored the folder key")
	}
	if objectKey == RemoteObjectKey(folderKey, otherChunk) || chunkKey == DeriveChunkKey(folderKey, otherChunk) {
		t.Error("derivation ignored the chunk hash")
	}
}

func TestSignAndVerify(t *testing.T) {
	device := deviceKeys(t)
	body := []byte("operation body")
	signature, err := Sign(device.SigningPrivateKey, body)
	if err != nil {
		t.Fatal(err)
	}
	digest := blake3.Sum256(body)
	if !ed25519.Verify(device.SigningPublicKey, digest[:], signature) {
		t.Fatal("signature does not verify over the BLAKE3 digest")
	}
	if !Verify(device.SigningPublicKey, body, signature) {
		t.Fatal("Verify rejected a valid signature")
	}
	other := deviceKeys(t)
	tampered := bytes.Clone(signature)
	tampered[0] ^= 1
	if Verify(other.SigningPublicKey, body, signature) ||
		Verify(device.SigningPublicKey, []byte("altered body"), signature) ||
		Verify(device.SigningPublicKey, body, tampered) ||
		Verify(device.SigningPublicKey, body, signature[:len(signature)-1]) ||
		Verify(nil, body, signature) {
		t.Fatal("Verify accepted a wrong key, modified data, or invalid signature")
	}
	if _, err := Sign(nil, body); err == nil {
		t.Fatal("Sign accepted an invalid private key")
	}
}

func deviceKeys(t *testing.T) DeviceKeypair {
	t.Helper()
	keys, err := GenerateDeviceKeypair()
	if err != nil {
		t.Fatal(err)
	}
	return keys
}

func wrap(t *testing.T, recipient DeviceKeypair, key Key) []byte {
	t.Helper()
	wrapped, err := WrapKey(recipient.BoxPublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return wrapped
}
