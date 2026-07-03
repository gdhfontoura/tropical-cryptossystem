package crypto

import (
	"bytes"
	"fmt"
	"math/bits"
	"testing"
)

func TestReversibilidade(t *testing.T) {
	key := []byte("chave-mestra-rapida-e-blindada32")
	cipher := NewCipher(key)

	textoClaro := []byte("Este eh um bloco seguro de 32B..")
	textoCifrado := make([]byte, BlockSize)
	textoRecuperado := make([]byte, BlockSize)

	cipher.EncryptBlock(textoCifrado, textoClaro)
	cipher.DecryptBlock(textoRecuperado, textoCifrado)

	if !bytes.Equal(textoClaro, textoRecuperado) {
		t.Fatalf("FALHA: Reversibilidade quebrada. Esperado %x, obtido %x", textoClaro, textoRecuperado)
	}
}

func TestEfeitoAvalanche(t *testing.T) {
	key := []byte("chave-mestra-rapida-e-blindada32")
	cipher := NewCipher(key)

	textoA := make([]byte, BlockSize)
	textoB := make([]byte, BlockSize)
	textoB[0] = 1

	cifradoA := make([]byte, BlockSize)
	cifradoB := make([]byte, BlockSize)

	cipher.EncryptBlock(cifradoA, textoA)
	cipher.EncryptBlock(cifradoB, textoB)

	bitsDiferentes := 0
	totalBits := BlockSize * 8

	for i := 0; i < BlockSize; i++ {
		xorVal := cifradoA[i] ^ cifradoB[i]
		bitsDiferentes += bits.OnesCount8(xorVal)
	}

	percentual := (float64(bitsDiferentes) / float64(totalBits)) * 100
	fmt.Printf("[SEGURANCA] SAC Avalanche: %.2f%% de mutacao (Ideal: ~50%%)\n", percentual)

	if percentual < 45.0 || percentual > 55.0 {
		t.Fatalf("FALHA: O Efeito Avalanche (SAC) esta fora da margem de seguranca.")
	}
}

func TestInvarianciaTranslacao(t *testing.T) {
	key := []byte("chave-mestra-rapida-e-blindada32")
	cipher := NewCipher(key)

	textoBase := make([]byte, BlockSize)
	cifradoBase := make([]byte, BlockSize)
	cipher.EncryptBlock(cifradoBase, textoBase)

	textoTransladado := make([]byte, BlockSize)
	var delta byte = 5
	for i := 0; i < BlockSize; i++ {
		textoTransladado[i] = delta
	}

	cifradoTransladado := make([]byte, BlockSize)
	cipher.EncryptBlock(cifradoTransladado, textoTransladado)

	falhasLineares := 0
	for i := 0; i < BlockSize; i++ {
		if cifradoTransladado[i] == cifradoBase[i]+delta {
			falhasLineares++
		}
	}

	fmt.Printf("[SEGURANCA] Invariancia de Translacao: %d bytes preservaram o Delta (Ideal: 0)\n", falhasLineares)

	if falhasLineares > 2 {
		t.Fatalf("FALHA CRITICA: O criptossistema sofreu bypass diferencial. Linearidade de translacao detectada.")
	}
}

func BenchmarkTropiFeistelEncrypt(b *testing.B) {
	key := make([]byte, BlockSize)
	cipher := NewCipher(key)
	src := make([]byte, BlockSize)
	dst := make([]byte, BlockSize)

	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		cipher.EncryptBlock(dst, src)
	}
}

func BenchmarkTropiFeistelDecrypt(b *testing.B) {
	key := make([]byte, BlockSize)
	cipher := NewCipher(key)
	src := make([]byte, BlockSize)
	dst := make([]byte, BlockSize)

	cipher.EncryptBlock(dst, src)

	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		cipher.DecryptBlock(src, dst)
	}
}
