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
	fmt.Println("TROPICAL CRYPTOSYSTEM - PERFORMANCE")

	group := algebra.DefaultGroup()
	seed := utils.GenerateRandomSeed()
	a := utils.ExpandSeed(seed, group.N)

	// 1. Diffie-Hellman key exchange
	startDH := time.Now()

	sA, pA := crypto.DHKeyGen(group, seed)
	sB, pB := crypto.DHKeyGen(group, seed)
	hint, secretBob := crypto.DHComputeBob(group, pA, sB)
	secretAlice := crypto.DHComputeAlice(group, hint, pB, sA)

	timeDH := time.Since(startDH)

	if bytes.Equal(secretBob, secretAlice) {
		fmt.Printf("\n[Diffie-Hellman] Shared key derived: %x...\n", secretAlice[:8])
		fmt.Printf("[DH timing] Total key exchange time: %v\n", timeDH)
	}

	// 2. ElGamal encryption and decryption
	originalMessage := []byte("The mouse gnawed the king's robe.")
	fmt.Printf("\n[ElGamal] Original message: '%s'\n", string(originalMessage))

	startElGamalEnc := time.Now()
	elGamalPublicKey, c := crypto.ElGamalEncrypt(group, originalMessage, pA, a)
	timeElGamalEnc := time.Since(startElGamalEnc)

	startElGamalDec := time.Now()
	paddedMessage := crypto.ElGamalDecrypt(group, elGamalPublicKey, c, sA)
	recoveredMessage := bytes.TrimRight(paddedMessage, "\x00")
	timeElGamalDec := time.Since(startElGamalDec)

	fmt.Printf("[ElGamal] Recovered message: '%s'\n", string(recoveredMessage))
	fmt.Printf("[ElGamal timing] Encryption time:   %v\n", timeElGamalEnc)
	fmt.Printf("[ElGamal timing] Decryption time: %v\n", timeElGamalDec)

	// 3. TropiFeistel block cipher
	fmt.Println("\n[TropiFeistel] Initializing the block cipher with the DH key...")

	tf := crypto.NewCipher(secretAlice)

	plaintextBlock := make([]byte, 32)
	copy(plaintextBlock, []byte("A 32-byte block for this demo.  "))
	encryptedBlock := make([]byte, 32)
	decryptedBlock := make([]byte, 32)

	// 32,768 blocks of 32 bytes = 1 MiB
	blockCount := 32768
	fmt.Printf("[TropiFeistel] Processing %d blocks...\n", blockCount)

	startTFEnc := time.Now()
	for i := 0; i < blockCount; i++ {
		tf.EncryptBlock(encryptedBlock, plaintextBlock)
	}
	timeTFEnc := time.Since(startTFEnc)

	startTFDec := time.Now()
	for i := 0; i < blockCount; i++ {
		tf.DecryptBlock(decryptedBlock, encryptedBlock)
	}
	timeTFDec := time.Since(startTFDec)

	totalBytes := float64(blockCount * 32)
	totalMiB := totalBytes / 1048576.0

	encryptMiBPerSecond := totalMiB / timeTFEnc.Seconds()
	decryptMiBPerSecond := totalMiB / timeTFDec.Seconds()

	fmt.Printf("[TropiFeistel timing] Encryption time (%.2f MiB):   %v (%.2f MiB/s)\n", totalMiB, timeTFEnc, encryptMiBPerSecond)
	fmt.Printf("[TropiFeistel timing] Decryption time (%.2f MiB): %v (%.2f MiB/s)\n", totalMiB, timeTFDec, decryptMiBPerSecond)

}
