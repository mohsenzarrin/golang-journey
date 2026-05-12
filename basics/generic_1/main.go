package main

import (
	"fmt"
)

type IntegerType interface {
	~int | int16 | int32 | uint | uint8
}
type FloatType interface {
	float32 | float64
}

func sum2[K IntegerType | FloatType](a, b K) K {
	return a + b
}
func sum[K int | float32](a, b K) K {
	return a + b
}
func main() {
	fmt.Println(sum[int](10, 20))
	fmt.Println(sum2[uint8](1, 80))
}
