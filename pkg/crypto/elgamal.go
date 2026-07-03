package crypto

import (
	"tropical/pkg/algebra"
	"tropical/pkg/utils"
)

func ElGamalEncrypt(group algebra.TropicalGroup, message []byte, pA []int16, a []int16) ([]int16, []int16) {
	sB := utils.SampleCBD(group.N, group.Beta)
	eB := utils.SampleCBD(group.N, group.Beta)

	pB := make([]int16, group.N)
	for i := 0; i < group.N; i++ {
		pB[i] = algebra.Convolution(a, sB, i, group) + eB[i]
	}

	e2 := utils.SampleCBD(group.N, group.Beta)
	c := make([]int16, group.N)

	for i := 0; i < group.N/8; i++ {
		for bit := 0; bit < 8; bit++ {
			idx := i*8 + bit
			var mExp int16 = 0

			if i < len(message) {
				val := (message[i] >> bit) & 1
				if val == 1 {
					mExp = 128
				}
			}

			mask := algebra.Convolution(pA, sB, idx, group) + e2[idx]
			c[idx] = (mExp + mask) % int16(group.Q)
			if c[idx] < 0 {
				c[idx] += int16(group.Q)
			}
		}
	}
	return pB, c
}

func ElGamalDecrypt(group algebra.TropicalGroup, pB []int16, c []int16, sA []int16) []byte {
	message := make([]byte, group.N/8)

	for i := 0; i < group.N/8; i++ {
		var currentByte byte = 0
		for bit := 0; bit < 8; bit++ {
			idx := i*8 + bit
			mask := algebra.Convolution(pB, sA, idx, group)
			sRec := (c[idx] - mask) % int16(group.Q)
			if sRec < 0 {
				sRec += int16(group.Q)
			}

			if sRec >= 64 && sRec <= 191 {
				currentByte |= (1 << bit)
			}
		}
		message[i] = currentByte
	}
	return message
}
