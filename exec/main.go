package main

import (
	"bytes"
	"fmt"
	"time"
	"tropical/pkg/algebra"
	"tropical/pkg/crypto"
	"tropical/pkg/utils"
)

func main() {
	fmt.Println("TROPICAL CRYPTOSSYSTEM - DESEMPENHO")

	group := algebra.DefaultGroup()
	seed := utils.GenerateRandomSeed()
	a := utils.ExpandSeed(seed, group.N)

	// 1- DIFFIE-HELLMAN (Completo)
	startDH := time.Now()

	sA, pA := crypto.DHKeyGen(group, seed)
	sB, pB := crypto.DHKeyGen(group, seed)
	hint, secretBob := crypto.DHComputeBob(group, pA, sB)
	secretAlice := crypto.DHComputeAlice(group, hint, pB, sA)

	timeDH := time.Since(startDH)

	if bytes.Equal(secretBob, secretAlice) {
		fmt.Printf("\n[Diffie-Hellman] Sucesso: Hash da Chave Mestra: %x...\n", secretAlice[:8])
		fmt.Printf("[Metrica DH] Tempo Total do Acordo de Chaves: %v\n", timeDH)
	}

	// 2- ELGAMAL (Separado)
	textoOriginal := []byte("O rato roeu a roupa do rei de Roma.")
	fmt.Printf("\n[ElGamal] Mensagem Original: '%s'\n", string(textoOriginal))

	startElGamalEnc := time.Now()
	pB_elgamal, c := crypto.ElGamalEncrypt(group, textoOriginal, pA, a)
	timeElGamalEnc := time.Since(startElGamalEnc)

	startElGamalDec := time.Now()
	textoSujo := crypto.ElGamalDecrypt(group, pB_elgamal, c, sA)
	textoLimpo := bytes.TrimRight(textoSujo, "\x00")
	timeElGamalDec := time.Since(startElGamalDec)

	fmt.Printf("[ElGamal] Mensagem Recuperada: '%s'\n", string(textoLimpo))
	fmt.Printf("[Metrica ElGamal] Tempo de Cifracao:   %v\n", timeElGamalEnc)
	fmt.Printf("[Metrica ElGamal] Tempo de Decifracao: %v\n", timeElGamalDec)

	// 3. TROPIFEISTEL SIMETRICO
	fmt.Println("\n[TropiFeistel] Inicializando Cifra de Bloco com Chave do DH...")

	tf := crypto.NewCipher(secretAlice)

	blocoClaro := make([]byte, 32)
	copy(blocoClaro, []byte("Bloco ultrassecreto de 32 bytes!"))
	blocoCifrado := make([]byte, 32)
	blocoDecifrado := make([]byte, 32)

	// 32.768 blocos de 32 bytes = 1.048.576 bytes (1 Mb)
	numBlocos := 32768
	fmt.Printf("[TropiFeistel] Processando %d blocos...\n", numBlocos)

	startTFEnc := time.Now()
	for i := 0; i < numBlocos; i++ {
		tf.EncryptBlock(blocoCifrado, blocoClaro)
	}
	timeTFEnc := time.Since(startTFEnc)

	startTFDec := time.Now()
	for i := 0; i < numBlocos; i++ {
		tf.DecryptBlock(blocoDecifrado, blocoCifrado)
	}
	timeTFDec := time.Since(startTFDec)

	totalBytes := float64(numBlocos * 32)
	totalMB := totalBytes / 1048576.0

	mbpsEnc := totalMB / timeTFEnc.Seconds()
	mbpsDec := totalMB / timeTFDec.Seconds()

	fmt.Printf("[Metrica TropiFeistel] Tempo de Cifracao (%.2f MB):   %v (%.2f MB/s)\n", totalMB, timeTFEnc, mbpsEnc)
	fmt.Printf("[Metrica TropiFeistel] Tempo de Decifracao (%.2f MB): %v (%.2f MB/s)\n", totalMB, timeTFDec, mbpsDec)

}
