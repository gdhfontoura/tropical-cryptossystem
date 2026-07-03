package crypto

import (
	"testing"
	"tropical/pkg/algebra"
	"tropical/pkg/utils"
)

func BenchmarkDiffieHellmanFull(b *testing.B) {
	group := algebra.DefaultGroup()
	seed := utils.GenerateRandomSeed()

	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		sA, pA := DHKeyGen(group, seed)
		sB, pB := DHKeyGen(group, seed)
		hint, _ := DHComputeBob(group, pA, sB)
		_ = DHComputeAlice(group, hint, pB, sA)
	}
}

func BenchmarkElGamalEncrypt(b *testing.B) {
	group := algebra.DefaultGroup()
	seed := utils.GenerateRandomSeed()
	a := utils.ExpandSeed(seed, group.N)
	_, pA := DHKeyGen(group, seed)
	msg := make([]byte, 64)

	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		_, _ = ElGamalEncrypt(group, msg, pA, a)
	}
}

func BenchmarkElGamalDecrypt(b *testing.B) {
	group := algebra.DefaultGroup()
	seed := utils.GenerateRandomSeed()
	a := utils.ExpandSeed(seed, group.N)
	sA, pA := DHKeyGen(group, seed)
	msg := make([]byte, 64)
	pB, c := ElGamalEncrypt(group, msg, pA, a)

	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		_ = ElGamalDecrypt(group, pB, c, sA)
	}
}
