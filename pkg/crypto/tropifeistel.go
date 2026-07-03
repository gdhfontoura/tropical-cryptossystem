package crypto

import (
	"encoding/binary"
	"math/bits"
)

const (
	BlockSize = 32
	Rounds    = 16
	WeylConst = 0x9E37
)

type TropiFeistel struct {
	subkeys [Rounds][8]uint16
}

func minConstantTime(a, b uint16) uint16 {
	diff := int32(a) - int32(b)
	mask := uint16(diff >> 31)

	return (a & mask) | (b & ^mask)
}

func NewCipher(masterKey []byte) *TropiFeistel {
	if len(masterKey) != 32 {
		panic("tropifeistel: a chave mestra deve ter exatamente 32 bytes (256 bits)")
	}

	tf := &TropiFeistel{}
	var state [16]uint16

	for i := 0; i < 16; i++ {
		state[i] = binary.BigEndian.Uint16(masterKey[i*2 : i*2+2])
	}

	for r := 0; r < Rounds; r++ {
		for i := 0; i < 8; i++ {
			state[i] = (state[i] ^ state[i+8]) + uint16((r+1)*WeylConst)
			state[i+8] = bits.RotateLeft16(state[i+8], 5) ^ state[i]

			tf.subkeys[r][i] = state[i]
		}
	}

	return tf
}

func tropicalConvolution(a, b [8]uint16) [8]uint16 {
	var c [8]uint16
	for k := 0; k < 8; k++ {
		var acc uint16 = 0xFFFF

		for j := 0; j < 8; j++ {
			idx := (k - j) % 8
			if idx < 0 {
				idx += 8
			}

			termo := a[j] + b[idx]

			diff := int32(termo) - int32(acc)
			mask := uint16(diff >> 31)

			acc = (termo & mask) | (acc & ^mask)
		}
		c[k] = acc
	}
	return c
}

func roundFunction(R [8]uint16, K [8]uint16) [8]uint16 {
	var R_prime [8]uint16

	for i := 0; i < 8; i++ {
		R_prime[i] = (R[i] ^ K[i]) + (uint16(i) * WeylConst)
	}

	conv := tropicalConvolution(R_prime, K)

	var diffused [8]uint16
	for i := 0; i < 8; i++ {
		diffused[(i-3+8)%8] = bits.RotateLeft16(conv[i], 7)
	}
	return diffused
}

func (tf *TropiFeistel) processBlock(dst, src []byte, decrypt bool) {
	if len(src) != BlockSize || len(dst) != BlockSize {
		panic("tropifeistel: tamanho de bloco invalido")
	}

	var L, R [8]uint16

	for i := 0; i < 8; i++ {
		L[i] = binary.BigEndian.Uint16(src[i*2 : i*2+2])
		R[i] = binary.BigEndian.Uint16(src[16+i*2 : 16+i*2+2])
	}

	for i := 0; i < Rounds; i++ {
		round := i
		if decrypt {
			round = Rounds - 1 - i
		}

		fOut := roundFunction(R, tf.subkeys[round])
		var R_next [8]uint16
		for j := 0; j < 8; j++ {
			R_next[j] = L[j] ^ fOut[j]
		}

		L = R
		R = R_next
	}

	for i := 0; i < 8; i++ {
		binary.BigEndian.PutUint16(dst[i*2:i*2+2], R[i])
		binary.BigEndian.PutUint16(dst[16+i*2:16+i*2+2], L[i])
	}
}

func (tf *TropiFeistel) EncryptBlock(dst, src []byte) {
	tf.processBlock(dst, src, false)
}

func (tf *TropiFeistel) DecryptBlock(dst, src []byte) {
	tf.processBlock(dst, src, true)
}
