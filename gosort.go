// Name Surname StudentID
// Resources used: Claude (Anthropic AI) - conversation link: <PASTE LINK HERE>; Tour of Go (https://go.dev/tour); lab description
package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

const (
	StudentName    = "YourName"
	StudentSurname = "YourSurname"
	StudentID      = "YourStudentID"
)

// ChunkCount returns ceil(sqrt(n)), but never fewer than 4.
// Claude (AI): prompt "write appropriate code for this instructions, follow closely and dont hallucinate"
// Link: <PASTE LINK HERE>
//
//	I used its integer-only approach to ceil(sqrt(n)) so no floating point is involved.
func ChunkCount(n int) int {
	r := 0
	for r*r < n { // smallest r with r*r >= n, i.e. ceil(sqrt(n))
		r++
	}
	if r < 4 {
		return 4
	}
	return r
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Sizes differ by at most 1 and the larger chunks come first.
// The chunks are sub-slices of nums (they share its memory).
func SplitChunks(nums []int, k int) [][]int {
	if k < 1 {
		return nil
	}
	base := len(nums) / k
	extra := len(nums) % k // the first `extra` chunks get one more element

	chunks := make([][]int, 0, k)
	start := 0
	for i := 0; i < k; i++ {
		size := base
		if i < extra {
			size++
		}
		end := start + size
		chunks = append(chunks, nums[start:end:end])
		start = end
	}
	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.
// a and b are not changed.
func MergeTwo(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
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

// MergeAll merges any number of sorted chunks into one new sorted slice.
// It merges neighbouring pairs round by round using MergeTwo.
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return []int{}
	}
	if len(chunks) == 1 {
		return MergeTwo(chunks[0], nil) // returns a copy
	}

	level := make([][]int, len(chunks))
	copy(level, chunks) // do not change the caller's slice of chunks

	for len(level) > 1 {
		next := make([][]int, 0, (len(level)+1)/2)
		for i := 0; i < len(level); i += 2 {
			if i+1 < len(level) {
				next = append(next, MergeTwo(level[i], level[i+1]))
			} else {
				next = append(next, level[i]) // odd one out moves on
			}
		}
		level = next
	}
	return level[0]
}

// SortChunks calls sortFn(chunk) for every chunk, each in its own goroutine,
// and returns only after all goroutines have finished.
// AI (Claude): prompt "write appropriate code for this instructions, follow closely and dont hallucinate"
// Link: <PASTE LINK HERE>
//
//	I used the sync.WaitGroup pattern described in section 6 of the lab text.
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	for _, chunk := range chunks {
		wg.Add(1) // before starting the goroutine
		go func(c []int) {
			defer wg.Done()
			sortFn(c)
		}(chunk)
	}
	wg.Wait()
}

// ConcurrentSort sorts nums using chunks sorted in parallel. nums is not changed.
func ConcurrentSort(nums []int) []int {
	// Copy first: chunks are sub-slices, and sorting them would sort nums too.
	cp := make([]int, len(nums))
	copy(cp, nums)

	chunks := SplitChunks(cp, ChunkCount(len(cp)))
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text.
// Blank lines are skipped. On the first invalid line it returns an error
// containing "line N", where N counts from 1 and includes blank lines.
func ParseNumbers(text string) ([]int, error) {
	result := make([]int, 0)
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		line = strings.TrimSpace(line) // removes spaces, tabs and \r
		if line == "" {
			continue
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}
		result = append(result, n)
	}
	return result, nil
}
