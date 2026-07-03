package crypto

import (
	"crypto/rand"
	"crypto/sha256"
	"tropical/pkg/algebra"
	"tropical/pkg/utils"
)

func DHKeyGen(group algebra.TropicalGroup, seed []byte) ([]int16, []int16) {
	s := utils.SampleCBD(group.N, group.Beta)
	e := utils.SampleCBD(group.N, group.Beta)
	a := utils.ExpandSeed(seed, group.N)
	p := make([]int16, group.N)

	for i := 0; i < group.N; i++ {
		p[i] = algebra.Convolution(a, s, i, group) + e[i]
	}
	return s, p
}

func DHComputeBob(group algebra.TropicalGroup, pA []int16, sB []int16) ([]int16, []byte) {
	kB := make([]int16, group.N)
	for i := 0; i < group.N; i++ {
		kB[i] = algebra.Convolution(pA, sB, i, group)
	}

	entropy := make([]byte, group.N/8)
	rand.Read(entropy)

	sAnchored := make([]int16, group.N)
	for i := 0; i < len(entropy); i++ {
		for bit := 0; bit < 8; bit++ {
			idx := i*8 + bit
			if ((entropy[i] >> bit) & 1) == 1 {
				sAnchored[idx] = 128
			} else {
				sAnchored[idx] = 0
			}
		}
	}

	e2 := utils.SampleCBD(group.N, group.Beta)
	hint := make([]int16, group.N)
	for i := 0; i < group.N; i++ {
		mask := kB[i] + e2[i]
		hint[i] = (sAnchored[i] + mask) % int16(group.Q)
		if hint[i] < 0 {
			hint[i] += int16(group.Q)
		}
	}

	hash := sha256.Sum256(entropy)
	return hint, hash[:]
}

func DHComputeAlice(group algebra.TropicalGroup, hint []int16, pB []int16, sA []int16) []byte {
	kA := make([]int16, group.N)
	for i := 0; i < group.N; i++ {
		kA[i] = algebra.Convolution(pB, sA, i, group)
	}

	entropy := make([]byte, group.N/8)
	for i := 0; i < group.N/8; i++ {
		var currentByte byte = 0
		for bit := 0; bit < 8; bit++ {
			idx := i*8 + bit
			sRec := (hint[idx] - kA[idx]) % int16(group.Q)
			if sRec < 0 {
				sRec += int16(group.Q)
			}

			if sRec >= 64 && sRec <= 191 {
				currentByte |= (1 << bit)
			}
		}
		entropy[i] = currentByte
	}

	hash := sha256.Sum256(entropy)
	return hash[:]
}
