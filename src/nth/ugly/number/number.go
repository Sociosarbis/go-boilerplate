package number

func gcd(a, b int64) int64 {
	if a < b {
		a, b = b, a
	}
	for a%b != 0 {
		a, b = b, a%b
	}
	return b
}

func lcm(a, b int64) int64 {
	g := gcd(a, b)
	return a / g * b
}

func count(k, a, b, c int64) int64 {
	out := k / a
	out += k / b
	l1 := lcm(a, b)
	out -= k / l1
	// 所有c
	out += k / c
	// a和c共同
	out -= k / lcm(a, c)
	// b和c共同
	out -= k / lcm(b, c)
	return out + k/lcm(l1, c)
}

func nthUglyNumber(n int, a int, b int, c int) int {
	min := a
	if b < min {
		min = b
	}
	if c < min {
		min = c
	}
	l := int64(min)
	r := int64(min * n)
	out := r
	for l <= r {
		mid := (l + r) >> 1
		if count(mid, int64(a), int64(b), int64(c)) >= int64(n) {
			out = mid
			r = mid - 1
		} else {
			l = mid + 1
		}
	}
	return int(out)
}
