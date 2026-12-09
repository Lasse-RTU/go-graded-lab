// Extra edge-case tests that try to predict the hidden grading tests.
// Not graded; only gosort.go is taken during grading.
//
//   go test -race -run TestX .        run only these
//   go test -race -run TestX9 -v .    one grade, verbose (shows timings)

package main

import (
	"context"
	"fmt"
	"go/format"
	"math"
	"math/rand"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// ---------- helpers ----------

func sortedCopy(s []int) []int {
	c := slices.Clone(s)
	slices.Sort(c)
	return c
}

func randomSorted(r *rand.Rand, n int) []int {
	return sortedCopy(randomInts(r, n, -1000, 1000))
}

func fullRangeInts(r *rand.Rand, n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = int(r.Uint64())
	}
	return out
}

// ---------- grade 4 ----------

func TestX4_ChunkCountSquareBoundaries(t *testing.T) {
	for k := 1; k <= 1000; k++ {
		sq := k * k
		if got, want := ChunkCount(sq), max(4, k); got != want {
			t.Errorf("ChunkCount(%d) = %d, want %d", sq, got, want)
		}
		if got, want := ChunkCount(sq+1), max(4, k+1); got != want {
			t.Errorf("ChunkCount(%d) = %d, want %d", sq+1, got, want)
		}
		if sq > 1 {
			if got, want := ChunkCount(sq-1), max(4, k); got != want {
				t.Errorf("ChunkCount(%d) = %d, want %d", sq-1, got, want)
			}
		}
	}
}

func TestX4_ChunkCountLarge(t *testing.T) {
	cases := map[int]int{
		3: 4, 4: 4, 5: 4, 15: 4,
		250_000: 500, 300_000: 548, 1_000_000: 1000, 1_000_001: 1001,
	}
	for n, want := range cases {
		if got := ChunkCount(n); got != want {
			t.Errorf("ChunkCount(%d) = %d, want %d", n, got, want)
		}
	}
}

func TestX4_ChunkCountNegative(t *testing.T) {
	if got := ChunkCount(-5); got != 4 {
		t.Logf("ChunkCount(-5) = %d (spec does not define negatives; 4 is the safe answer)", got)
	}
}

func TestX4_ResourcesLine(t *testing.T) {
	src, err := os.ReadFile("gosort.go")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.SplitN(string(src), "\n", 3)
	if len(lines) < 2 {
		t.Fatal("gosort.go has fewer than 2 lines")
	}
	second := lines[1]
	if !strings.HasPrefix(second, "// Resources used:") {
		t.Errorf("line 2 must start with \"// Resources used:\", got %q", second)
	}
	if strings.ContainsAny(second, "<>") {
		t.Errorf("line 2 still contains the <...> placeholder: %q", second)
	}
}

// ---------- grade 5 ----------

func TestX5_SplitChunksEdgeCases(t *testing.T) {
	checkSplit(t, []int{}, 4)
	checkSplit(t, nil, 4)
	checkSplit(t, []int{1, 2, 3}, 1)
	checkSplit(t, []int{1, 2, 3, 4}, 4)
	checkSplit(t, []int{1, 2}, 4)
	checkSplit(t, []int{42}, 7)
	checkSplit(t, nil, 1)

	chunks := SplitChunks([]int{7, 8}, 4)
	sizes := []int{}
	for _, c := range chunks {
		sizes = append(sizes, len(c))
	}
	if !slices.Equal(sizes, []int{1, 1, 0, 0}) {
		t.Errorf("SplitChunks([7 8], 4) sizes = %v, want [1 1 0 0]", sizes)
	}
}

func TestX5_SplitChunksExhaustive(t *testing.T) {
	r := rand.New(rand.NewSource(205))
	for n := 0; n <= 60; n++ {
		nums := randomInts(r, n, -100, 100)
		for k := 1; k <= 20; k++ {
			checkSplit(t, nums, k)
		}
	}
}

func TestX5_SplitChunksLarge(t *testing.T) {
	r := rand.New(rand.NewSource(215))
	n := 500_000
	checkSplit(t, randomInts(r, n, -1_000_000, 1_000_000), ChunkCount(n))
}

// Appending to one chunk should not overwrite the start of the next chunk.
// Not required by the spec, so only logged.
func TestX5_SplitChunksAppendSafety(t *testing.T) {
	nums := []int{1, 2, 3, 4, 5, 6, 7, 8}
	chunks := SplitChunks(nums, 4)
	_ = append(chunks[0], 99)
	if chunks[1][0] != 3 {
		t.Logf("appending to chunk 0 overwrote chunk 1 (use nums[start:end:end] to prevent this)")
	}
}

// ---------- grade 6 ----------

func TestX6_MergeTwoReturnsNewSlice(t *testing.T) {
	cases := []struct{ a, b []int }{
		{[]int{1, 2, 3}, nil},
		{[]int{1, 2, 3}, []int{}},
		{nil, []int{1, 2, 3}},
		{[]int{}, []int{4, 5}},
		{[]int{1, 3}, []int{2, 4}},
	}
	for _, c := range cases {
		a, b := slices.Clone(c.a), slices.Clone(c.b)
		got := MergeTwo(a, b)
		for i := range got {
			got[i] = -12345
		}
		if !equalInts(a, c.a) || !equalInts(b, c.b) {
			t.Errorf("MergeTwo(%v, %v): result shares memory with an input", c.a, c.b)
		}
	}
}

func TestX6_MergeTwoSpecialValues(t *testing.T) {
	cases := []struct{ a, b, want []int }{
		{[]int{math.MinInt, 0, math.MaxInt}, []int{math.MinInt, math.MaxInt},
			[]int{math.MinInt, math.MinInt, 0, math.MaxInt, math.MaxInt}},
		{[]int{7, 7, 7}, []int{7, 7}, []int{7, 7, 7, 7, 7}},
		{[]int{1, 2, 3, 4, 5}, []int{6}, []int{1, 2, 3, 4, 5, 6}},
		{[]int{6}, []int{1, 2, 3, 4, 5}, []int{1, 2, 3, 4, 5, 6}},
		{[]int{1}, []int{1}, []int{1, 1}},
		{[]int{2}, []int{1}, []int{1, 2}},
		{[]int{1, 10}, []int{2, 3, 4, 5}, []int{1, 2, 3, 4, 5, 10}},
		{[]int{-3, -2, -1}, []int{-10, 0}, []int{-10, -3, -2, -1, 0}},
		{[]int{}, []int{}, nil},
	}
	for _, c := range cases {
		if got := MergeTwo(slices.Clone(c.a), slices.Clone(c.b)); !equalInts(got, c.want) {
			t.Errorf("MergeTwo(%v, %v) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestX6_MergeTwoRandom(t *testing.T) {
	r := rand.New(rand.NewSource(206))
	for i := 0; i < 500; i++ {
		a := randomSorted(r, r.Intn(51))
		b := randomSorted(r, r.Intn(51))
		origA, origB := slices.Clone(a), slices.Clone(b)
		want := sortedCopy(append(slices.Clone(a), b...))
		got := MergeTwo(a, b)
		if !equalInts(got, want) {
			t.Fatalf("MergeTwo(%v, %v) = %v, want %v", origA, origB, got, want)
		}
		if !equalInts(a, origA) || !equalInts(b, origB) {
			t.Fatalf("MergeTwo changed its inputs")
		}
	}
}

func TestX6_MergeTwoLarge(t *testing.T) {
	r := rand.New(rand.NewSource(216))
	a := sortedCopy(fullRangeInts(r, 200_000))
	b := sortedCopy(fullRangeInts(r, 200_000))
	want := sortedCopy(append(slices.Clone(a), b...))
	var got []int
	if !runWithTimeout(t, 5*time.Second, func() { got = MergeTwo(a, b) }) {
		return
	}
	if !equalInts(got, want) {
		t.Errorf("MergeTwo on 2 x 200000 numbers: wrong result")
	}
}

// ---------- grade 7 ----------

func TestX7_MergeAllEdgeCases(t *testing.T) {
	cases := []struct {
		chunks [][]int
		want   []int
	}{
		{nil, nil},
		{[][]int{nil}, nil},
		{[][]int{nil, nil, nil}, nil},
		{[][]int{{3}}, []int{3}},
		{[][]int{{}, {}, {1, 2}}, []int{1, 2}},
		{[][]int{{1, 2}, {}, {}}, []int{1, 2}},
		{[][]int{{5, 6}, {1, 2}, {3, 4}}, []int{1, 2, 3, 4, 5, 6}},
		{[][]int{{1, 1}, {1}, {1, 1, 1}}, []int{1, 1, 1, 1, 1, 1}},
		{[][]int{{math.MaxInt}, {math.MinInt}, {0}}, []int{math.MinInt, 0, math.MaxInt}},
	}
	for _, c := range cases {
		if got := MergeAll(c.chunks); !equalInts(got, c.want) {
			t.Errorf("MergeAll(%v) = %v, want %v", c.chunks, got, c.want)
		}
	}
}

func TestX7_MergeAllSingleChunkNotAliased(t *testing.T) {
	chunk := []int{1, 2, 3}
	got := MergeAll([][]int{chunk})
	if len(got) > 0 {
		got[0] = 99
	}
	if chunk[0] != 1 {
		t.Errorf("MergeAll with one chunk returned that same chunk; changing the result changed the input")
	}
}

func TestX7_MergeAllManyChunks(t *testing.T) {
	r := rand.New(rand.NewSource(207))
	chunks := make([][]int, 1000)
	var all []int
	for i := range chunks {
		n := r.Intn(60)
		if i%7 == 0 {
			n = 0
		}
		chunks[i] = randomSorted(r, n)
		all = append(all, chunks[i]...)
	}
	orig := make([][]int, len(chunks))
	for i, c := range chunks {
		orig[i] = slices.Clone(c)
	}
	var got []int
	if !runWithTimeout(t, 5*time.Second, func() { got = MergeAll(chunks) }) {
		return
	}
	if !equalInts(got, sortedCopy(all)) {
		t.Errorf("MergeAll on 1000 chunks: wrong result")
	}
	for i := range chunks {
		if !equalInts(chunks[i], orig[i]) {
			t.Fatalf("MergeAll changed chunk %d", i)
		}
	}
}

// ---------- grade 8 ----------

func TestX8_SortChunksNoChunks(t *testing.T) {
	calls := atomic.Int32{}
	fn := func([]int) { calls.Add(1) }
	runWithTimeout(t, 2*time.Second, func() { SortChunks(nil, fn) })
	runWithTimeout(t, 2*time.Second, func() { SortChunks([][]int{}, fn) })
	if calls.Load() != 0 {
		t.Errorf("sortFn called %d times for zero chunks", calls.Load())
	}
}

func TestX8_SortChunksEmptyChunks(t *testing.T) {
	chunks := [][]int{nil, {}, {3, 1, 2}, {}, nil}
	calls := atomic.Int32{}
	fn := func(c []int) {
		calls.Add(1)
		SortChunk(c)
	}
	if !runWithTimeout(t, 2*time.Second, func() { SortChunks(chunks, fn) }) {
		return
	}
	if calls.Load() != int32(len(chunks)) {
		t.Errorf("sortFn called %d times, want %d (once per chunk, even empty ones)", calls.Load(), len(chunks))
	}
	if !slices.Equal(chunks[2], []int{1, 2, 3}) {
		t.Errorf("chunk 2 = %v, want [1 2 3]", chunks[2])
	}
}

func TestX8_SortChunksBarrierManyChunks(t *testing.T) {
	const k = 200
	chunks := make([][]int, k)
	for i := range chunks {
		chunks[i] = []int{3, 1, 2}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var started atomic.Int32
	allStarted := make(chan struct{})
	var once sync.Once
	var blocked atomic.Bool
	fn := func(c []int) {
		if started.Add(1) == k {
			once.Do(func() { close(allStarted) })
		}
		select {
		case <-allStarted:
		case <-ctx.Done():
			blocked.Store(true)
		}
		SortChunk(c)
	}
	if !runWithTimeout(t, 8*time.Second, func() { SortChunks(chunks, fn) }) {
		return
	}
	if blocked.Load() {
		t.Fatalf("only %d of %d chunks were running at the same time", started.Load(), k)
	}
}

func TestX8_SortChunksRealSortManyChunks(t *testing.T) {
	r := rand.New(rand.NewSource(208))
	chunks := make([][]int, 1000)
	for i := range chunks {
		chunks[i] = randomInts(r, r.Intn(200), -1000, 1000)
	}
	if !runWithTimeout(t, 5*time.Second, func() { SortChunks(chunks, SortChunk) }) {
		return
	}
	for i, c := range chunks {
		if !slices.IsSorted(c) {
			t.Fatalf("chunk %d not sorted after SortChunks returned", i)
		}
	}
}

// Chunks that are neighbouring sub-slices of one array (as ConcurrentSort
// produces) must not race with each other under -race.
func TestX8_SortChunksSubSlicesNoRace(t *testing.T) {
	r := rand.New(rand.NewSource(218))
	nums := randomInts(r, 10_000, -1000, 1000)
	chunks := SplitChunks(nums, ChunkCount(len(nums)))
	if !runWithTimeout(t, 5*time.Second, func() { SortChunks(chunks, SortChunk) }) {
		return
	}
	for i, c := range chunks {
		if !slices.IsSorted(c) {
			t.Fatalf("chunk %d not sorted", i)
		}
	}
}

// ---------- grade 9 ----------

func TestX9_ConcurrentSortEdgeCases(t *testing.T) {
	checkConcurrentSort(t, nil)
	checkConcurrentSort(t, []int{})
	checkConcurrentSort(t, []int{1})
	checkConcurrentSort(t, []int{2, 1})
	checkConcurrentSort(t, []int{1, 2})
	checkConcurrentSort(t, []int{4, 4, 4, 4, 4, 4, 4, 4, 4})
	checkConcurrentSort(t, []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12})
	checkConcurrentSort(t, []int{12, 11, 10, 9, 8, 7, 6, 5, 4, 3, 2, 1})
	checkConcurrentSort(t, []int{math.MaxInt, math.MinInt, 0, -1, 1, math.MaxInt, math.MinInt})
	checkConcurrentSort(t, []int{0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0})
}

func TestX9_ConcurrentSortEverySize(t *testing.T) {
	r := rand.New(rand.NewSource(209))
	for n := 0; n <= 300; n++ {
		checkConcurrentSort(t, randomInts(r, n, -20, 20))
	}
}

func TestX9_ConcurrentSortResultNotAliased(t *testing.T) {
	nums := []int{5, 3, 9, 1, 7, 2, 8, 4, 6, 0}
	orig := slices.Clone(nums)
	got := ConcurrentSort(nums)
	for i := range got {
		got[i] = -1
	}
	if !slices.Equal(nums, orig) {
		t.Errorf("changing ConcurrentSort's result changed its input")
	}
}

func TestX9_ConcurrentSortLarge(t *testing.T) {
	r := rand.New(rand.NewSource(219))
	for _, n := range []int{300_000, 1_000_000} {
		t.Run(fmt.Sprintf("n=%d", n), func(t *testing.T) {
			nums := fullRangeInts(r, n)
			start := time.Now()
			checkConcurrentSort(t, nums)
			t.Logf("n=%d took %v", n, time.Since(start))
		})
	}
}

func TestX9_ConcurrentSortLargeSortedAndReversed(t *testing.T) {
	n := 200_000
	asc := make([]int, n)
	desc := make([]int, n)
	for i := range asc {
		asc[i] = i
		desc[i] = n - i
	}
	checkConcurrentSort(t, asc)
	checkConcurrentSort(t, desc)
}

// ---------- grade 10 ----------

func TestX10_ParseNumbersValidExtra(t *testing.T) {
	cases := []struct {
		text string
		want []int
	}{
		{"007\n", []int{7}},
		{"-0\n+0\n0", []int{0, 0, 0}},
		{"9223372036854775807\n-9223372036854775808\n", []int{math.MaxInt, math.MinInt}},
		{"1", []int{1}},
		{"\r\n\r\n", nil},
		{"\r", nil},
		{"1\r\n2\n3\r\n", []int{1, 2, 3}},
		{"\n\n\n1\n2\n\n\n", []int{1, 2}},
		{" \t 3 \t \n\t\t4", []int{3, 4}},
		{"\t\r\n-12\r\n", []int{-12}},
	}
	for _, c := range cases {
		got, err := ParseNumbers(c.text)
		if err != nil {
			t.Errorf("ParseNumbers(%q) returned error %v", c.text, err)
			continue
		}
		if !equalInts(got, c.want) {
			t.Errorf("ParseNumbers(%q) = %v, want %v", c.text, got, c.want)
		}
	}
}

func TestX10_ParseNumbersErrorsExtra(t *testing.T) {
	twelve := strings.Repeat("1\n", 11) + "bad\n"
	cases := []struct {
		text string
		line int
	}{
		{"9223372036854775808\n", 1},
		{"-9223372036854775809\n", 1},
		{"+\n", 1},
		{"-\n", 1},
		{"1\n1e3\n", 2},
		{"0x10\n", 1},
		{"1_000\n", 1},
		{"1,5\n", 1},
		{"--5\n", 1},
		{"5-\n", 1},
		{"1\n2\n3\nfoo\nbar\n", 4},
		{"\n\n\n\n\nx\n", 6},
		{"1\r\n\r\nzz\r\n", 3},
		{twelve, 12},
		{"1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n11\n12\n13\n14\n15\n16\n17\n18\n19\n20\n21\nX", 22},
	}
	for _, c := range cases {
		got, err := ParseNumbers(c.text)
		if err == nil {
			t.Errorf("ParseNumbers(%q) returned no error, want one for line %d", c.text, c.line)
			continue
		}
		re := regexp.MustCompile(`(?i)\bline\s+` + strconv.Itoa(c.line) + `\b`)
		if msg := err.Error(); !re.MatchString(msg) {
			t.Errorf("ParseNumbers(%q) error %q must contain \"line %d\"", c.text, msg, c.line)
		}
		if got != nil {
			t.Logf("ParseNumbers(%q) returned %v with the error (Go convention: return nil)", c.text, got)
		}
	}
}

func TestX10_ParseNumbersLarge(t *testing.T) {
	r := rand.New(rand.NewSource(210))
	nums := fullRangeInts(r, 200_000)
	var b strings.Builder
	for i, n := range nums {
		if i%1000 == 0 {
			b.WriteString("\n  \r\n")
		}
		fmt.Fprintf(&b, " %d\r\n", n)
	}
	got, err := ParseNumbers(b.String())
	if err != nil {
		t.Fatalf("ParseNumbers on 200000 lines: %v", err)
	}
	if !equalInts(got, nums) {
		t.Errorf("ParseNumbers on 200000 lines: wrong result")
	}
}

func TestX10_Gofmt(t *testing.T) {
	src, err := os.ReadFile("gosort.go")
	if err != nil {
		t.Fatal(err)
	}
	formatted, err := format.Source(src)
	if err != nil {
		t.Fatalf("gosort.go does not parse: %v", err)
	}
	if string(formatted) != string(src) {
		t.Errorf("gosort.go is not gofmt-formatted: run gofmt -w gosort.go")
	}
}
