package crypto

import (
	"bytes"
	"testing"
	"tropical/pkg/algebra"
	"tropical/pkg/utils"
)

func TestDiffieHellmanKeyAgreement(t *testing.T) {
	group := algebra.DefaultGroup()
	seed := utils.GenerateRandomSeed()

	sA, pA := DHKeyGen(group, seed)
	sB, pB := DHKeyGen(group, seed)

	hint, secretBob := DHComputeBob(group, pA, sB)
	secretAlice := DHComputeAlice(group, hint, pB, sA)

	if !bytes.Equal(secretBob, secretAlice) {
		t.Fatalf("Diffie-Hellman shared secrets differ")
	}
}

func TestElGamalRoundTrip(t *testing.T) {
	group := algebra.DefaultGroup()
	seed := utils.GenerateRandomSeed()
	a := utils.ExpandSeed(seed, group.N)

	sA, pA := DHKeyGen(group, seed)
	originalMessage := []byte("Cryptography project test")

	pB, c := ElGamalEncrypt(group, originalMessage, pA, a)
	recoveredMessage := ElGamalDecrypt(group, pB, c, sA)

	if !bytes.HasPrefix(recoveredMessage, originalMessage) {
		t.Fatalf("ElGamal recovered message differs from the original")
	}
}
