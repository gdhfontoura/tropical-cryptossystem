package crypto

import (
	"bytes"
	"testing"
	"tropical/pkg/algebra"
	"tropical/pkg/utils"
)

func TestDiffieHellman_Funcional(t *testing.T) {
	group := algebra.DefaultGroup()
	seed := utils.GenerateRandomSeed()

	sA, pA := DHKeyGen(group, seed)
	sB, pB := DHKeyGen(group, seed)

	hint, secretBob := DHComputeBob(group, pA, sB)
	secretAlice := DHComputeAlice(group, hint, pB, sA)

	if !bytes.Equal(secretBob, secretAlice) {
		t.Fatalf("Erro no Diffie-Hellman: Segredos compartilhados divergem")
	}
}

func TestElGamal_Funcional(t *testing.T) {
	group := algebra.DefaultGroup()
	seed := utils.GenerateRandomSeed()
	a := utils.ExpandSeed(seed, group.N)

	sA, pA := DHKeyGen(group, seed)
	msgOriginal := []byte("Validacao do Edital 2026")

	pB, c := ElGamalEncrypt(group, msgOriginal, pA, a)
	msgRecuperada := ElGamalDecrypt(group, pB, c, sA)

	if !bytes.HasPrefix(msgRecuperada, msgOriginal) {
		t.Fatalf("Erro no ElGamal: Mensagem recuperada esta corrompida")
	}
}
