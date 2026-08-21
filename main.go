package main

import (
	"fmt"

	"github.com/ferranbt/test-ci/internal/mathutil"
)

func main() {
	fmt.Println("2 + 3 =", mathutil.Add(2, 3))
	fmt.Println("4 * 5 =", mathutil.Multiply(4, 5))
}
