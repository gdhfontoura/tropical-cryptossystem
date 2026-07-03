package algebra

type TropicalGroup struct {
	N    int
	Q    int
	Beta int
}

func DefaultGroup() TropicalGroup {
	return TropicalGroup{
		N:    512,
		Q:    256,
		Beta: 12,
	}
}

func Convolution(a []int16, b []int16, k int, group TropicalGroup) int16 {
	var minVal int16 = 32767

	for i := 0; i < group.N; i++ {
		j := (k - i + group.N) % group.N

		sum := (a[i] + b[j]) % int16(group.Q)
		if sum < 0 {
			sum += int16(group.Q)
		}

		diff := int32(sum) - int32(minVal)
		mask := int16(diff >> 31)

		minVal = (sum & mask) | (minVal & ^mask)
	}
	return minVal
}
