package math

type Integer interface {
	int | int8 | int16 | int32 | int64 |
		uint | uint8 | uint16 | uint32 | uint64
}

type Number interface{ Integer | float32 | float64 }

// PowMod returns base^exp
// time: O(log exp), space: O(1)
func Pow[B Number, E Integer](base B, exp E) B {
	if exp < 0 {
		return 1 / Pow(base, -exp)
	}
	if base == 0 || base == 1 {
		return base
	}

	res := B(1)
	for exp != 0 {
		if exp&1 == 1 {
			res *= base
		}
		base *= base
		exp >>= 1
	}
	return res
}

// PowMod returns (base^exp) % mod
// exp must be non-negative
// mod must be greater than 1
// time: O(log exp), space: O(1)
func PowMod[T Integer](base, exp, mod T) T {
	if base == 0 || base == 1 {
		return base
	}

	res := T(1)
	for exp != 0 {
		if exp&1 == 1 {
			res = (res * base) % mod
		}
		base = (base * base) % mod
		exp >>= 1
	}
	return res
}

// ModInv returns modular multiplicative inverse (1/n) % mod = (n^(-1)) % mod
// n and mod must be relatively prime
// mod must be greater than 1
// time: O(log exp), space: O(1)
func ModInv[T Integer](n, mod T) T { return PowMod(n, mod-2, mod) }

// IsPrime returns true if n is a prime number or false otherwise
// time: O(sqrt(n)), space: O(1)
func IsPrime[T Integer](n T) bool {
	if n <= 2 || n&1 == 0 {
		return n == 2
	}

	for i := T(3); i*i <= n; i += 2 {
		if n%i == 0 {
			return false
		}
	}
	return true
}

// GetPrimeFactors returns a list of prime factors of n without duplicates
// sorted in increasing order
// time: O(sqrt(n)), space: O(1)
func GetPrimeFactors(n int) []int {
	primes := []int{}
	if n&1 == 0 {
		primes = append(primes, 2)
		for n&1 == 0 {
			n >>= 1
		}
	}
	for i := 3; i*i <= n; i += 2 {
		if n%i == 0 {
			primes = append(primes, i)
			for n%i == 0 {
				n /= i
			}
		}
	}
	if n > 1 {
		primes = append(primes, n)
	}
	return primes
}

// GetPrimeTags returns a boolean array (arr) of size n+1 where arr[i] is true
// if i is a prime number and false otherwise
// function uses sieve of Eratosthenes algorithm
// time: O(n log log n), space: O(n)
func GetPrimeTags[T Integer](n T) []bool {
	if n < 2 {
		return make([]bool, max(n+1, 0))
	}

	primeTags := make([]bool, n+1)
	primeTags[2] = true
	for i := T(3); i <= n; i += 2 {
		primeTags[i] = true
	}
	for i := T(3); i*i <= n; i += 2 {
		if primeTags[i] {
			for j := i * i; j <= n; j += i {
				primeTags[j] = false
			}
		}
	}
	return primeTags
}

// GCD returns greatest common divisor of a and b
// function uses Euclidean algorithm
// time: O(log min(a,b)), space: O(1)
func GCD[T Integer](a, b T) T {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// LCM returns least common multiple of a and b
// time: O(log min(a,b)), space: O(1)
func LCM[T Integer](a, b T) T { return a / GCD(a, b) * b }

func Abs[T Number](x T) T {
	if x < 0 {
		return -x
	}
	return x
}

func IsPowerOfTwo[T Integer](x T) bool { return x > 0 && x&(x-1) == 0 }
