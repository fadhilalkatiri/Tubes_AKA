package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
)

//go:embed index.html
var indexHTML []byte

type algo struct {
	Label string
	Run   func(a, b Seq) int
}

var algos = map[string]algo{
	"iter":  {"Iteratif (DP)", LCSIterative},
	"naive": {"Rekursif naif", LCSRecursive},
	"memo":  {"Rekursif + memoization", LCSMemo},
}
var algoOrder = []string{"iter", "naive", "memo"}

const (
	maxN     = 5000 // batas aman memori tabel n*m
	naiveMax = 16   // batas rekursif naif pada kasus terburuk/acak (eksponensial)
)

func makePair(kasus string, n int) (Seq, Seq) {
	switch kasus {
	case "best":
		return BestCase(n)
	case "random":
		return RandomCase(n)
	}
	return WorstCase(n)
}

func naiveLimit(kasus string) int {
	if kasus == "best" {
		return maxN // kasus terbaik hanya O(n), aman sampai batas maksimum
	}
	return naiveMax
}

type benchResponse struct {
	Sizes  []int                 `json:"sizes"`
	Labels map[string]string     `json:"labels"`
	Series map[string][]*float64 `json:"series"`
	Notes  []string              `json:"notes"`
}

func handleBenchmark(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	kasus := q.Get("kasus")
	repeat, _ := strconv.Atoi(q.Get("repeat"))
	if repeat < 1 || repeat > 20 {
		repeat = 3
	}

	var sizes []int
	for _, s := range strings.Split(q.Get("sizes"), ",") {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 {
			http.Error(w, "Ukuran input harus bilangan bulat positif, dipisah koma.", 400)
			return
		}
		sizes = append(sizes, n)
	}
	var chosen []string
	for _, k := range algoOrder {
		for _, c := range strings.Split(q.Get("algos"), ",") {
			if c == k {
				chosen = append(chosen, k)
			}
		}
	}
	if len(sizes) == 0 || len(chosen) == 0 {
		http.Error(w, "Isi ukuran input dan pilih minimal satu algoritma.", 400)
		return
	}

	resp := benchResponse{Labels: map[string]string{}, Series: map[string][]*float64{}}
	// urutkan & buang duplikat/di atas batas
	seen := map[int]bool{}
	for _, n := range sizes {
		if n > maxN {
			resp.Notes = append(resp.Notes, fmt.Sprintf("n = %d dilewati (batas %d demi memori).", n, maxN))
			continue
		}
		if !seen[n] {
			seen[n] = true
			resp.Sizes = append(resp.Sizes, n)
		}
	}
	for i := 0; i < len(resp.Sizes); i++ {
		for j := i + 1; j < len(resp.Sizes); j++ {
			if resp.Sizes[j] < resp.Sizes[i] {
				resp.Sizes[i], resp.Sizes[j] = resp.Sizes[j], resp.Sizes[i]
			}
		}
	}

	skipped := false
	for _, k := range chosen {
		resp.Labels[k] = algos[k].Label
		resp.Series[k] = make([]*float64, len(resp.Sizes))
	}
	for idx, n := range resp.Sizes {
		a, b := makePair(kasus, n)
		for _, k := range chosen {
			if k == "naive" && n > naiveLimit(kasus) {
				skipped = true
				continue
			}
			v := Measure(algos[k].Run, a, b, repeat, k != "naive")
			resp.Series[k][idx] = &v
		}
	}
	if skipped {
		resp.Notes = append(resp.Notes, fmt.Sprintf(
			"Rekursif naif dilewati untuk n > %d karena waktunya eksponensial (kosong di tabel).", naiveLimit(kasus)))
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func handleSimilarity(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	wa, wb := strings.Fields(strings.ToLower(q.Get("a"))), strings.Fields(strings.ToLower(q.Get("b")))
	k := q.Get("algo")
	al, ok := algos[k]
	if !ok {
		http.Error(w, "Algoritma tidak dikenal.", 400)
		return
	}
	if len(wa) == 0 || len(wb) == 0 {
		http.Error(w, "Kedua judul harus diisi.", 400)
		return
	}
	if k == "naive" && len(wa)+len(wb) > 24 {
		http.Error(w, "Judul terlalu panjang untuk rekursif naif (maks. 24 kata total). Pilih algoritma lain.", 400)
		return
	}
	ids := map[string]int{}
	conv := func(ws []string) Seq {
		s := make(Seq, len(ws))
		for i, x := range ws {
			if _, ok := ids[x]; !ok {
				ids[x] = len(ids)
			}
			s[i] = ids[x]
		}
		return s
	}
	a, b := conv(wa), conv(wb)
	lcs := al.Run(a, b)
	json.NewEncoder(w).Encode(map[string]any{
		"lcs":   lcs,
		"score": Similarity(lcs, len(a), len(b)),
		"ms":    Measure(al.Run, a, b, 5, true),
	})
}

// Mode terminal: go run . bench
func runCLI() {
	show := func(title string, kasus string, sizes []int, keys []string) {
		fmt.Println("\n" + title)
		fmt.Printf("%6s", "n")
		for _, k := range keys {
			fmt.Printf(" %24s", algos[k].Label+" (ms)")
		}
		fmt.Println()
		for _, n := range sizes {
			a, b := makePair(kasus, n)
			fmt.Printf("%6d", n)
			for _, k := range keys {
				if k == "naive" && n > naiveLimit(kasus) {
					fmt.Printf(" %24s", "-")
					continue
				}
				fmt.Printf(" %24.6f", Measure(algos[k].Run, a, b, 3, k != "naive"))
			}
			fmt.Println()
		}
	}
	x, y := WorstCase(5)
	fmt.Println("Cek: LCS RUMAH vs MURAH =", LCSIterative(Seq{'R', 'U', 'M', 'A', 'H'}, Seq{'M', 'U', 'R', 'A', 'H'}), "(harus 3)", len(x), len(y))
	all := []string{"iter", "naive", "memo"}
	show("KASUS TERBURUK", "worst", []int{1, 4, 8, 10, 12, 14, 16}, all)
	show("KASUS TERBAIK", "best", []int{10, 100, 500}, all)
	show("INPUT BESAR (tanpa rekursif naif)", "worst", []int{100, 500, 1000, 2000}, []string{"iter", "memo"})
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "bench" {
		runCLI()
		return
	}
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(indexHTML)
	})
	http.HandleFunc("/api/benchmark", handleBenchmark)
	http.HandleFunc("/api/similarity", handleSimilarity)
	addr := "localhost:8080"
	fmt.Println("Website berjalan di http://" + addr + "  (Ctrl+C untuk berhenti)")
	log.Fatal(http.ListenAndServe(addr, nil))
}