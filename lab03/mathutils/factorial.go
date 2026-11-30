package mathutils

import "math/big"

func Factorial(n int) *big.Int {
	if n < 0 {
		return nil
	}
	v := big.NewInt(1)
	for i := 2; i <= n; i++ {
		v.Mul(v, big.NewInt(int64(i)))
	}
	return v
}
