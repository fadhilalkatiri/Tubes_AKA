package main

import (
	"math/rand"
	"time"
)

// Seq adalah barisan karakter (kode rune) atau kata (id kata).
type Seq = []int

// 1. ITERATIF: Dynamic Programming bottom-up -> O(n*m)
func LCSIterative(a, b Seq) int {
	n, m := len(a), len(b)
	dp := make([][]int32, n+1)
	for i := range dp {
		dp[i] = make([]int32, m+1)
	}
	for i := 1; i <= n; i++ {
		for j := 1; j <= m; j++ {
			if a[i-1] == b[j-1] {
				dp[i][j] = dp[i-1][j-1] + 1
			} else if dp[i-1][j] >= dp[i][j-1] {
				dp[i][j] = dp[i-1][j]
			} else {
				dp[i][j] = dp[i][j-1]
			}
		}
	}
	return int(dp[n][m])
}

// 2. REKURSIF NAIF -> eksponensial pada kasus terburuk, O(n) pada kasus terbaik
func LCSRecursive(a, b Seq) int {
	var solve func(i, j int) int
	solve = func(i, j int) int {
		if i == 0 || j == 0 {
			return 0
		}
		if a[i-1] == b[j-1] {
			return 1 + solve(i-1, j-1)
		}
		x, y := solve(i-1, j), solve(i, j-1)
		if x > y {
			return x
		}
		return y
	}
	return solve(len(a), len(b))
}

// 3. REKURSIF + MEMOIZATION -> O(n*m)
func LCSMemo(a, b Seq) int {
	n, m := len(a), len(b)
	memo := make([][]int32, n+1)
	for i := range memo {
		memo[i] = make([]int32, m+1)
		for j := range memo[i] {
			memo[i][j] = -1
		}
	}
	var solve func(i, j int) int32
	solve = func(i, j int) int32 {
		if i == 0 || j == 0 {
			return 0
		}
		if memo[i][j] >= 0 {
			return memo[i][j]
		}
		var res int32
		if a[i-1] == b[j-1] {
			res = 1 + solve(i-1, j-1)
		} else {
			x, y := solve(i-1, j), solve(i, j-1)
			if x > y {
				res = x
			} else {
				res = y
			}
		}
		memo[i][j] = res
		return res
	}
	return int(solve(n, m))
}

// Similarity: skor kemiripan 0..1 = 2*LCS / (n+m)
func Similarity(lcs, n, m int) float64 {
	if n+m == 0 {
		return 1
	}
	return 2 * float64(lcs) / float64(n+m)
}

// ---------- Pengukur waktu ----------

var sink int // mencegah compiler membuang pemanggilan

// Measure mengembalikan rata-rata waktu dalam milidetik.
func Measure(f func(a, b Seq) int, a, b Seq, repeat int, warmup bool) float64 {
	if warmup {
		sink += f(a, b)
	}
	var total time.Duration
	for r := 0; r < repeat; r++ {
		start := time.Now()
		sink += f(a, b)
		total += time.Since(start)
	}
	return float64(total) / float64(repeat) / 1e6
}

// ---------- Pembuat data uji ----------

func repeatSeq(v, n int) Seq {
	s := make(Seq, n)
	for i := range s {
		s[i] = v
	}
	return s
}

// WorstCase: tidak ada karakter yang sama -> rekursi naif bercabang maksimal.
func WorstCase(n int) (Seq, Seq) { return repeatSeq('a', n), repeatSeq('b', n) }

// BestCase: dua teks identik -> rekursi naif hanya satu cabang per langkah.
func BestCase(n int) (Seq, Seq) { return repeatSeq('a', n), repeatSeq('a', n) }

// RandomCase: huruf acak a-e dengan seed tetap supaya bisa diulang.
func RandomCase(n int) (Seq, Seq) {
	r := rand.New(rand.NewSource(int64(n)))
	a, b := make(Seq, n), make(Seq, n)
	for i := 0; i < n; i++ {
		a[i] = 'a' + r.Intn(5)
		b[i] = 'a' + r.Intn(5)
	}
	return a, b
}