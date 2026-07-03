package utils

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
)

func GenerateRandomSeed() []byte {
	seed := make([]byte, 32)
	rand.Read(seed)
	return seed
}

func ExpandSeed(seed []byte, n int) []int16 {
	block, _ := aes.NewCipher(seed)
	stream := cipher.NewCTR(block, make([]byte, aes.BlockSize))
	outBytes := make([]byte, n)
	stream.XORKeyStream(outBytes, make([]byte, n))

	out := make([]int16, n)
	for i := 0; i < n; i++ {
		out[i] = int16(outBytes[i])
	}
	return out
}

func SampleCBD(n int, beta int) []int16 {
	noise := make([]int16, n)
	randBytes := make([]byte, n*beta*2)
	rand.Read(randBytes)

	for i := 0; i < n; i++ {
		var sum int16 = 0
		for j := 0; j < beta; j++ {
			idx := (i*beta + j) * 2
			bit1 := int16(randBytes[idx] & 1)
			bit2 := int16(randBytes[idx+1] & 1)
			sum += (bit1 - bit2)
		}
		noise[i] = sum
	}
	return noise
}
