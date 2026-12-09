// Lasse Fenske 260ADM040
// Resources used: <every AI tool, website and book you used; details in comments where you used them>

package main

import (
	"errors"
	"math"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "Lasse"
	StudentSurname = "Fenske"
	StudentID      = "260ADM040"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
func ChunkCount(n int) int {
	k := math.Ceil(math.Sqrt(float64(n)))
	if k > 4 {
		return int(k)
	}
	return 4
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
func SplitChunks(nums []int, k int) [][]int {
	length := len(nums)
	chunk_size := len(nums) / k
	remainder := length % k
	result := make([][]int, k)
	start := 0
	for i := 0; i < k; i++ {
		end := start + chunk_size
		if remainder != 0 {
			end++
			remainder--
		}
		result[i] = nums[start:end]
		start = end
	}
	return result
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
func MergeTwo(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b))
	if len(a) == 0 {
		result = append(result, b...)
	}
	if len(b) == 0 {
		result = append(result, a...)
	}
	for i, j := 0, 0; i < len(a) && j < len(b); {
		if a[i] < b[j] {
			result = append(result, a[i])
			i++
			if i == len(a) {
				result = append(result, b[j:]...)
			}
		} else {
			result = append(result, b[j])
			j++
			if j == len(b) {
				result = append(result, a[i:]...)
			}
		}
	}
	return result
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
	result := make([]int, 0)
	for i := 0; i < len(chunks); i++ {
		result = MergeTwo(result, chunks[i])
	}
	return result
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	for i := 0; i < len(chunks); i++ {
		wg.Add(1)
		go func(c []int) {
			defer wg.Done()
			sortFn(c)
		}(chunks[i])
	}
	wg.Wait()
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	result := make([]int, 0, len(nums))
	result = append(result, nums...)
	chunk_count := ChunkCount(len(result))
	chunks := SplitChunks(result, chunk_count)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	result := make([]int, 0)
	lines := strings.Split(text, "\n")
	for i:= 0; i < len(lines); i++ {
		line := lines[i]
		line = strings.TrimSpace(line)
		if strings.Compare(line, "") == 0{
			continue
		}
		line = strings.TrimSpace(line)
		number, err := strconv.Atoi(line)
		if err != nil {
			return result, errors.New("line " + strconv.Itoa(i + 1) + " " + err.Error())
		}
		result = append(result, number)
	}

	return result, nil
}
