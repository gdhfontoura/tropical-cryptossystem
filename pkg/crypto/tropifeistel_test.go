package crypto

import (
	"bytes"
	"fmt"
	"math/bits"
	"testing"
)

// Fixed key bytes shared by the empirical checks.
var tropiFeistelTestKey = [BlockSize]byte{
	0x63, 0x68, 0x61, 0x76, 0x65, 0x2d, 0x6d, 0x65,
	0x73, 0x74, 0x72, 0x61, 0x2d, 0x72, 0x61, 0x70,
	0x69, 0x64, 0x61, 0x2d, 0x65, 0x2d, 0x62, 0x6c,
	0x69, 0x6e, 0x64, 0x61, 0x64, 0x61, 0x33, 0x32,
}

func TestTropiFeistelRoundTrip(t *testing.T) {
	cipher := NewCipher(tropiFeistelTestKey[:])

	plaintext := []byte("This is a 32-byte test message!!")
	ciphertext := make([]byte, BlockSize)
	recovered := make([]byte, BlockSize)

	cipher.EncryptBlock(ciphertext, plaintext)
	cipher.DecryptBlock(recovered, ciphertext)

	if !bytes.Equal(plaintext, recovered) {
		t.Fatalf("round trip failed: want %x, got %x", plaintext, recovered)
	}
}

func TestTropiFeistelAvalanche(t *testing.T) {
	cipher := NewCipher(tropiFeistelTestKey[:])

	plaintextA := make([]byte, BlockSize)
	plaintextB := make([]byte, BlockSize)
	plaintextB[0] = 1

	ciphertextA := make([]byte, BlockSize)
	ciphertextB := make([]byte, BlockSize)

	cipher.EncryptBlock(ciphertextA, plaintextA)
	cipher.EncryptBlock(ciphertextB, plaintextB)

	changedBits := 0
	totalBits := BlockSize * 8

	for i := 0; i < BlockSize; i++ {
		xorVal := ciphertextA[i] ^ ciphertextB[i]
		changedBits += bits.OnesCount8(xorVal)
	}

	percentage := (float64(changedBits) / float64(totalBits)) * 100
	fmt.Printf("Avalanche sample: %.2f%% of output bits changed\n", percentage)

	if percentage < 45.0 || percentage > 55.0 {
		t.Fatal("avalanche sample outside the expected 45–55% range")
	}
}

func TestTropiFeistelTranslation(t *testing.T) {
	cipher := NewCipher(tropiFeistelTestKey[:])

	basePlaintext := make([]byte, BlockSize)
	baseCiphertext := make([]byte, BlockSize)
	cipher.EncryptBlock(baseCiphertext, basePlaintext)

	shiftedPlaintext := make([]byte, BlockSize)
	var delta byte = 5
	for i := 0; i < BlockSize; i++ {
		shiftedPlaintext[i] = delta
	}

	shiftedCiphertext := make([]byte, BlockSize)
	cipher.EncryptBlock(shiftedCiphertext, shiftedPlaintext)

	matchingBytes := 0
	for i := 0; i < BlockSize; i++ {
		if shiftedCiphertext[i] == baseCiphertext[i]+delta {
			matchingBytes++
		}
	}

	fmt.Printf("Translation sample: %d ciphertext bytes preserved the input delta\n", matchingBytes)

	if matchingBytes > 2 {
		t.Fatalf("translation sample preserved the input delta in more than two ciphertext bytes")
	}
}

func BenchmarkTropiFeistelEncrypt(b *testing.B) {
	key := make([]byte, BlockSize)
	cipher := NewCipher(key)
	src := make([]byte, BlockSize)
	dst := make([]byte, BlockSize)

	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		cipher.EncryptBlock(dst, src)
	}
}

func BenchmarkTropiFeistelDecrypt(b *testing.B) {
	key := make([]byte, BlockSize)
	cipher := NewCipher(key)
	src := make([]byte, BlockSize)
	dst := make([]byte, BlockSize)

	cipher.EncryptBlock(dst, src)

	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		cipher.DecryptBlock(src, dst)
	}
}
