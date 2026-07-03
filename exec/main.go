package main

import (
	"bytes"
	"fmt"
	"tropical/pkg/algebra"
	"tropical/pkg/crypto"
	"tropical/pkg/utils"
)

func main() {
	fmt.Println("Demonstracao Diffie Hellman e ElGamal.")

	group := algebra.DefaultGroup()

	seed := utils.GenerateRandomSeed()
	a := utils.ExpandSeed(seed, group.N)

	fmt.Println("\nDiffie-Hellman: ")
	sA, pA := crypto.DHKeyGen(group, seed)
	sB, pB := crypto.DHKeyGen(group, seed)
	fmt.Printf("Chaves geradas (Tamanho: %d bytes)\n", len(pA))

	hint, secretBob := crypto.DHComputeBob(group, pA, sB)
	secretAlice := crypto.DHComputeAlice(group, hint, pB, sA)

	if bytes.Equal(secretBob, secretAlice) {
		fmt.Printf("Sucesso: \nHash da Chave: %x\n", secretAlice[:10])
	} else {
		fmt.Println("Erro: falha no Diffie-Hellman.")
	}

	fmt.Println("\nElGamal: ")
	textoOriginal := []byte("O rato roeu a roupa do rei de Roma.")
	fmt.Printf("Mensagem original: '%s'\n", string(textoOriginal))

	pB_elgamal, c := crypto.ElGamalEncrypt(group, textoOriginal, pA, a)
	fmt.Printf("Mensagem cifrada: %x\n", c)

	textoSujo := crypto.ElGamalDecrypt(group, pB_elgamal, c, sA)
	textoLimpo := bytes.TrimRight(textoSujo, "\x00")

	fmt.Printf("Mensagem Recuperada: '%s'\n", string(textoLimpo))
}
