// Reshma Rajendran 251ADB037
// Resources used: <claude ai, https://claude.ai/chat/ffa1cb73-9d70-425c-80ca-f04ab6d81f25; 1)How do I calculate ceil(sqrt(n)) in Go with a minimum value of 4, including when n is 0 or negative?
// 2)How do I split a Go slice into k chunks so sizes differ by at most 1, larger chunks come first, empty chunks are produced when len(nums) < k, and each chunk is copied cleanly?
// 3)How do I merge a slice of sorted chunks (including empty slices or an empty chunk list) into one sorted slice using MergeTwo?
// 4)How do I copy an input slice before splitting and sorting chunks so the caller's slice stays unchanged, then merge everything with MergeAll?>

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
	StudentName    = "Reshma"
	StudentSurname = "Rajendran"
	StudentID      = "251ADB037"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
func ChunkCount(n int) int {
	if n <= 0 {
		return 4
	}
	count := int(math.Ceil(math.Sqrt(float64(n))))
	if count < 4 {
		return 4
	}
	return count
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
func SplitChunks(nums []int, k int) [][]int {
	if k <= 0 {
		return nil
	}
	chunks := make([][]int, k)
	base := len(nums) / k
	rem := len(nums) % k
	offset := 0
	for i := 0; i < k; i++ {
		size := base
		if i < rem {
			size++
		}
		chunk := make([]int, size)
		copy(chunk, nums[offset:offset+size])
		chunks[i] = chunk
		offset += size
	}
	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
func MergeTwo(a, b []int) []int {
	merged := make([]int, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			merged = append(merged, a[i])
			i++
		} else {
			merged = append(merged, b[j])
			j++
		}
	}
	merged = append(merged, a[i:]...)
	merged = append(merged, b[j:]...)
	return merged
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return []int{}
	}

	current := make([][]int, len(chunks))
	copy(current, chunks)

	for len(current) > 1 {
		next := make([][]int, 0, (len(current)+1)/2)
		for i := 0; i+1 < len(current); i += 2 {
			next = append(next, MergeTwo(current[i], current[i+1]))
		}
		if len(current)%2 == 1 {
			next = append(next, current[len(current)-1])
		}
		current = next
	}

	return current[0]
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	for _, chunk := range chunks {
		wg.Add(1)
		go func(c []int) {
			defer wg.Done()
			sortFn(c)
		}(chunk)
	}
	wg.Wait()
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	copied := make([]int, len(nums))
	copy(copied, nums)
	k := ChunkCount(len(copied))
	chunks := SplitChunks(copied, k)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	lines := strings.Split(text, "\n")
	nums := make([]int, 0, len(lines))
	for idx, raw := range lines {
		lineNum := idx + 1
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		val, err := strconv.Atoi(trimmed)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", lineNum, trimmed)
		}
		nums = append(nums, val)
	}
	return nums, nil
}
