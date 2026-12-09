// Public sample tests for the gosort-lite lab.
//
//   go test -race .                 run everything
//   go test -race -run TestG5 .     run only the grade-5 tests
//
// Grading uses MORE tests than these (edge cases, other data, big inputs) and
// replaces this file. Passing these is a good sign, not a guarantee: follow
// the rules in the assignment, not just these tests.

package main

import (
	"context"
	"go/parser"
	"go/token"
	"math/rand"
	"os"
	"reflect"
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

func randomInts(r *rand.Rand, n, lo, hi int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = lo + r.Intn(hi-lo+1)
	}
	return out
}

func sortedRandom(r *rand.Rand, n int) []int {
	s := randomInts(r, n, -50, 50)
	slices.Sort(s)
	return s
}

// equalInts treats nil and empty slices as equal.
func equalInts(a, b []int) bool {
	if len(a) == 0 && len(b) == 0 {
		return true
	}
	return reflect.DeepEqual(a, b)
}

// runWithTimeout fails the test if f does not return in time
// (catches deadlocks and missing wg.Done() without hanging the grader).
func runWithTimeout(t *testing.T, d time.Duration, f func()) bool {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		f()
	}()
	select {
	case <-done:
		return true
	case <-time.After(d):
		t.Errorf("function did not return within %v (deadlock or missing wg.Done/Wait?)", d)
		return false
	}
}

// ---------- grade 4: header + ChunkCount ----------

func TestG4_StudentConstants(t *testing.T) {
	for name, v := range map[string]string{
		"StudentName": StudentName, "StudentSurname": StudentSurname, "StudentID": StudentID,
	} {
		if v == "" || v == "Name" || v == "Surname" || v == "StudentID" {
			t.Errorf("%s is still the placeholder %q", name, v)
		}
		if strings.ContainsAny(v, " _") {
			t.Errorf("%s = %q must not contain spaces or underscores", name, v)
		}
	}
}

func TestG4_HeaderComment(t *testing.T) {
	src, err := os.ReadFile("gosort.go")
	if err != nil {
		t.Fatal(err)
	}
	first := strings.SplitN(string(src), "\n", 2)[0]
	if !strings.HasPrefix(first, "//") || !strings.Contains(first, StudentID) ||
		!strings.Contains(first, StudentSurname) {
		t.Errorf("line 1 of gosort.go must be: // %s %s %s   (got %q)",
			StudentName, StudentSurname, StudentID, first)
	}
}

func TestG4_ChunkCount(t *testing.T) {
	cases := map[int]int{
		0: 4, 1: 4, 2: 4, 9: 4, 10: 4, 16: 4, 17: 5, 20: 5, 25: 5, 26: 6,
		36: 6, 37: 7, 99: 10, 100: 10, 101: 11, 1000: 32, 10000: 100,
	}
	for n, want := range cases {
		if got := ChunkCount(n); got != want {
			t.Errorf("ChunkCount(%d) = %d, want %d", n, got, want)
		}
	}
}

// ---------- grade 5: SplitChunks ----------

func checkSplit(t *testing.T, nums []int, k int) {
	t.Helper()
	orig := slices.Clone(nums)
	chunks := SplitChunks(nums, k)
	if len(chunks) != k {
		t.Errorf("SplitChunks(len %d, k=%d) returned %d chunks, want %d", len(nums), k, len(chunks), k)
		return
	}
	var joined []int
	for i, c := range chunks {
		want := len(nums) / k
		if i < len(nums)%k {
			want++
		}
		if len(c) != want {
			t.Errorf("SplitChunks(len %d, k=%d): chunk %d has %d elements, want %d",
				len(nums), k, i, len(c), want)
		}
		joined = append(joined, c...)
	}
	if !equalInts(joined, orig) {
		t.Errorf("SplitChunks(len %d, k=%d): chunks joined together are not the original numbers in order",
			len(nums), k)
	}
	if !equalInts(nums, orig) {
		t.Errorf("SplitChunks changed its input slice")
	}
}

func TestG5_SplitChunks(t *testing.T) {
	checkSplit(t, []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, 4)
	checkSplit(t, []int{9, 8, 7, 6, 5, 4, 3, 2}, 4)
	checkSplit(t, []int{5, 1, 4}, 3)
	r := rand.New(rand.NewSource(105))
	for _, n := range []int{11, 17, 26, 99, 100, 1001} {
		checkSplit(t, randomInts(r, n, -1000, 1000), ChunkCount(n))
	}
}

// ---------- grade 6: MergeTwo (+ no sort/slices import) ----------

func TestG6_NoSortImport(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "gosort.go", nil, parser.ImportsOnly)
	if err != nil {
		t.Fatal(err)
	}
	for _, imp := range f.Imports {
		switch strings.Trim(imp.Path.Value, `"`) {
		case "sort", "slices":
			t.Errorf("gosort.go must not import %s: write the merge yourself", imp.Path.Value)
		}
	}
}

func TestG6_MergeTwo(t *testing.T) {
	cases := []struct{ a, b, want []int }{
		{[]int{1, 3, 5}, []int{2, 4, 6}, []int{1, 2, 3, 4, 5, 6}},
		{[]int{1, 2, 3}, []int{4, 5}, []int{1, 2, 3, 4, 5}},
		{[]int{4, 5}, []int{1, 2, 3}, []int{1, 2, 3, 4, 5}},
		{[]int{1, 1, 2}, []int{1, 2, 2}, []int{1, 1, 1, 2, 2, 2}},
		{[]int{-5, 0, 7}, []int{-6, 8}, []int{-6, -5, 0, 7, 8}},
		{[]int{}, []int{1, 2}, []int{1, 2}},
		{[]int{3}, []int{}, []int{3}},
		{nil, nil, nil},
	}
	for _, c := range cases {
		a, b := slices.Clone(c.a), slices.Clone(c.b)
		if got := MergeTwo(a, b); !equalInts(got, c.want) {
			t.Errorf("MergeTwo(%v, %v) = %v, want %v", c.a, c.b, got, c.want)
		}
		if !equalInts(a, c.a) || !equalInts(b, c.b) {
			t.Errorf("MergeTwo(%v, %v) changed its inputs", c.a, c.b)
		}
	}
}

// ---------- grade 7: MergeAll ----------

func TestG7_MergeAll(t *testing.T) {
	cases := []struct {
		chunks [][]int
		want   []int
	}{
		{[][]int{{1, 4}, {2, 5}, {3, 6}, {0, 7}}, []int{0, 1, 2, 3, 4, 5, 6, 7}},
		{[][]int{{5}, {4}, {3}, {2}, {1}}, []int{1, 2, 3, 4, 5}},
		{[][]int{{1, 2, 3}}, []int{1, 2, 3}},
		{[][]int{{}, {2}, {}, {1}}, []int{1, 2}},
		{[][]int{{}, {}, {}, {}}, nil},
		{[][]int{}, nil},
	}
	for _, c := range cases {
		if got := MergeAll(c.chunks); !equalInts(got, c.want) {
			t.Errorf("MergeAll(%v) = %v, want %v", c.chunks, got, c.want)
		}
	}
}

// ---------- grade 8: SortChunks ----------

// Every call to sortFn waits until ALL calls have started. A sequential
// implementation only ever has one call running, so it can never get past
// this barrier and the test reports it. Real goroutines pass at once.
func TestG8_SortChunksIsConcurrent(t *testing.T) {
	const k = 6
	chunks := make([][]int, k)
	for i := range chunks {
		chunks[i] = []int{100*i + 3, 100*i + 1, 100*i + 2}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	var mu sync.Mutex
	started := 0
	allStarted := make(chan struct{})
	var blocked atomic.Bool

	sortFn := func(c []int) {
		mu.Lock()
		started++
		if started == k {
			close(allStarted)
		}
		mu.Unlock()
		select {
		case <-allStarted:
		case <-ctx.Done():
			blocked.Store(true)
		}
		slices.Sort(c)
	}

	if !runWithTimeout(t, 5*time.Second, func() { SortChunks(chunks, sortFn) }) {
		return
	}
	if blocked.Load() {
		t.Fatalf("chunks were not sorted at the same time: each chunk needs its own goroutine")
	}
}

func TestG8_SortChunksWaitsAndSortsEveryChunkOnce(t *testing.T) {
	r := rand.New(rand.NewSource(108))
	const k = 10
	chunks := make([][]int, k)
	for i := range chunks {
		chunks[i] = append([]int{1000 + i}, randomInts(r, 20, 0, 999)...) // 1000+i marks the chunk
	}
	var mu sync.Mutex
	calls := map[int]int{}
	sortFn := func(c []int) {
		time.Sleep(30 * time.Millisecond) // makes a missing Wait visible
		mu.Lock()
		calls[slices.Max(c)]++
		mu.Unlock()
		slices.Sort(c)
	}
	if !runWithTimeout(t, 5*time.Second, func() { SortChunks(chunks, sortFn) }) {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	for i, c := range chunks {
		if n := calls[1000+i]; n != 1 {
			t.Errorf("chunk %d: sortFn called %d times, want exactly 1", i, n)
		}
		if !slices.IsSorted(c) {
			t.Errorf("chunk %d not sorted when SortChunks returned: did you wait for all goroutines?", i)
		}
	}
}

// ---------- grade 9: ConcurrentSort ----------

func checkConcurrentSort(t *testing.T, nums []int) {
	t.Helper()
	orig := slices.Clone(nums)
	want := slices.Clone(nums)
	slices.Sort(want)
	var got []int
	if !runWithTimeout(t, 10*time.Second, func() { got = ConcurrentSort(nums) }) {
		return
	}
	if !equalInts(got, want) {
		if len(nums) <= 30 {
			t.Errorf("ConcurrentSort(%v) = %v, want %v", orig, got, want)
		} else {
			t.Errorf("ConcurrentSort on %d numbers: wrong result", len(nums))
		}
	}
	if !equalInts(nums, orig) {
		t.Errorf("ConcurrentSort changed its input slice (len %d): sort a copy", len(nums))
	}
}

func TestG9_ConcurrentSort(t *testing.T) {
	checkConcurrentSort(t, []int{5, 2, 9, 1, 7, 3, 8, 6, 4, 10})
	checkConcurrentSort(t, []int{3, 3, 1, 1, 2, 2, 0, 0, -1, -1, 3})
	r := rand.New(rand.NewSource(109))
	for _, n := range []int{10, 17, 50, 101, 1000, 12345} {
		checkConcurrentSort(t, randomInts(r, n, -1000, 1000))
	}
}

// ---------- grade 10: ParseNumbers + gofmt ----------

func TestG10_ParseNumbers(t *testing.T) {
	cases := []struct {
		text string
		want []int
	}{
		{"1\n2\n3\n", []int{1, 2, 3}},
		{"1\n2\n3", []int{1, 2, 3}},
		{"  42 \n\t-7\t\n+5\n", []int{42, -7, 5}},
		{"10\r\n20\r\n30\r\n", []int{10, 20, 30}},
		{"\n\n5\n\n   \n6\n\n", []int{5, 6}},
		{"0\n-0\n", []int{0, 0}},
		{"", nil},
		{"\n  \n", nil},
	}
	for _, c := range cases {
		got, err := ParseNumbers(c.text)
		if err != nil {
			t.Errorf("ParseNumbers(%q) returned error %v, want %v", c.text, err, c.want)
			continue
		}
		if !equalInts(got, c.want) {
			t.Errorf("ParseNumbers(%q) = %v, want %v", c.text, got, c.want)
		}
	}
}

func TestG10_ParseNumbersErrors(t *testing.T) {
	cases := []struct {
		text string
		line int
	}{
		{"abc\n", 1},
		{"1\n2\nabc\n", 3},
		{"1\n\n2.5\n", 3},
		{"1\n2\n3\n4\n12 34\n", 5},
		{"\n\n\nx1\n", 4},
		{"5\r\n6\r\nseven\r\n", 3},
		{"1\n#2\n", 2},
	}
	for _, c := range cases {
		_, err := ParseNumbers(c.text)
		if err == nil {
			t.Errorf("ParseNumbers(%q) returned no error, want one for line %d", c.text, c.line)
			continue
		}
		re := regexp.MustCompile(`(?i)\bline\s+` + strconv.Itoa(c.line) + `\b`)
		if msg := err.Error(); !re.MatchString(msg) {
			t.Errorf("ParseNumbers(%q) error %q must contain \"line %d\"", c.text, msg, c.line)
		}
	}
}
