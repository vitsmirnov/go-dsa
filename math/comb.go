// combinatorics
package math

// C returns binomial coefficient C(n, k)
// n and k must be non-negative
// mod must be greater than 1
// formula: n! / (k! * (n-k)!)
func C[T Integer](n, k, mod T) T {
	if k > n {
		return 0
	}
	if k == n || k == 0 {
		return 1
	}

	nFactDivNKFact := T(1) // n! / (n-k)!
	for i := n - k + 1; i <= n; i++ {
		nFactDivNKFact = (nFactDivNKFact * i) % mod
	}
	kFact := T(1) // k!
	for i := T(2); i <= k; i++ {
		kFact = (kFact * i) % mod
	}
	return (nFactDivNKFact * ModInv(kFact, mod)) % mod
}

func PascalsTriangle(n int, mod int) [][]int {
	triangle := make([][]int, n)
	for i := range triangle {
		triangle[i] = make([]int, i+1)
		triangle[i][0] = 1
		triangle[i][i] = 1
		for j, e := 1, i/2; j <= e; j++ {
			triangle[i][j] = (triangle[i-1][j-1] + triangle[i-1][j]) % mod
			triangle[i][i-j] = triangle[i][j]
		}
	}
	return triangle
}
