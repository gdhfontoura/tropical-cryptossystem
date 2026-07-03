package algebra

import (
	"testing"
)

func convolutionConditional(a []int16, b []int16, k int, group TropicalGroup) int16 {
	var minVal int16 = 32767
	for i := 0; i < group.N; i++ {
		j := (k - i) % group.N
		if j < 0 {
			j += group.N
		}
		sum := a[i] + b[j]
		if sum < minVal {
			minVal = sum
		}
	}
	return minVal
}

func BenchmarkConvolutionConditional(b *testing.B) {
	group := DefaultGroup()
	arrA := make([]int16, group.N)
	arrB := make([]int16, group.N)

	for i := 0; i < group.N; i++ {
		arrA[i] = int16(i)
		arrB[i] = int16(group.N - i)
	}

	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		_ = convolutionConditional(arrA, arrB, 256, group)
	}
}

func BenchmarkConvolutionModular(b *testing.B) {
	group := DefaultGroup()
	arrA := make([]int16, group.N)
	arrB := make([]int16, group.N)

	for i := 0; i < group.N; i++ {
		arrA[i] = int16(i)
		arrB[i] = int16(group.N - i)
	}

	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		_ = Convolution(arrA, arrB, 256, group)
	}
}
