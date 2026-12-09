// Lasse Fenske 260ADM040
// Resources used: Claude Code (Claude Opus 5.5, Anthropic; https://claude.ai/code/cshk_01EeicikHASeNuCVpgTHqsemCrFxmcVq9ZpPpJYCS6e2LT; the link requires a login, in case that doesn't work please check the file claude-code-session-export), GeeksforGeeks "Merge Sort" https://www.geeksforgeeks.org/dsa/merge-sort/

package main

import (
	"fmt"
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
	chunkSize := length / k
	remainder := length % k
	result := make([][]int, k)
	start := 0
	for i := 0; i < k; i++ {
		end := start + chunkSize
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
// AI (Claude Code): prompt "check if it fulfills the requirements and go standards"
// Used its suggestion to append the leftovers of a and b after the loop.
func MergeTwo(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] < b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}
	result = append(result, a[i:]...)
	result = append(result, b[j:]...)
	return result
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
// AI (Claude Code): prompt "write additional tests that cover edge cases, large amounts of numbers"
// Its tests showed my first version was too slow; used its suggestion to merge in pairs.
// GeeksforGeeks "Merge Sort": idea of merging pairwise. The loop is my own.
func MergeAll(chunks [][]int) []int {
	for len(chunks) > 1 {
		merged := make([][]int, 0)
		for i := 0; i < len(chunks); i += 2 {
			if i+1 < len(chunks) {
				result := MergeTwo(chunks[i], chunks[i+1])
				merged = append(merged, result)
			} else {
				merged = append(merged, chunks[i])
			}
		}
		chunks = merged
	}
	if len(chunks) == 0 {
		return []int{}
	}
	return append([]int{}, chunks[0]...)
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
	chunkCount := ChunkCount(len(result))
	chunks := SplitChunks(result, chunkCount)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
// AI (Claude Code): prompt "check if it fulfills the requirements and go standards"
// Used its suggestion: fmt.Errorf for the message, return nil on error.
func ParseNumbers(text string) ([]int, error) {
	result := make([]int, 0)
	lines := strings.Split(text, "\n")
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		number, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}
		result = append(result, number)
	}

	return result, nil
}
