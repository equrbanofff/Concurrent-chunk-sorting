// Elgun Gurbanov 251ADB148
// Resources used: ChatGPT (OpenAI), conversation link: INSERT_CHAT_LINK; course assignment instructions.

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

const (
	StudentName    = "Elgun"
	StudentSurname = "Gurbanov"
	StudentID      = "251ADB148"
)

// AI (ChatGPT): prompt "bunun hamsini edib mene hazir kod ata bilersenki githuba kopyaliyib linki atim". Link: INSERT_CHAT_LINK.
// ChatGPT generated the implementations of all seven functions below using the assignment requirements.
func ChunkCount(n int) int {
	if n <= 16 {
		return 4
	}
	return int(math.Ceil(math.Sqrt(float64(n))))
}

// AI (ChatGPT): same prompt and link above; balanced chunk sizes.
func SplitChunks(nums []int, k int) [][]int {
	chunks := make([][]int, k)
	base, extra := len(nums)/k, len(nums)%k
	start := 0
	for i := range chunks {
		size := base
		if i < extra {
			size++
		}
		end := start + size
		chunks[i] = nums[start:end:end]
		start = end
	}
	return chunks
}

// AI (ChatGPT): same prompt and link above; two-index merge.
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

// AI (ChatGPT): same prompt and link above; pairwise merging.
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return []int{}
	}
	if len(chunks) == 1 {
		return MergeTwo(chunks[0], nil)
	}
	mid := len(chunks) / 2
	return MergeTwo(MergeAll(chunks[:mid]), MergeAll(chunks[mid:]))
}

// AI (ChatGPT): same prompt and link above; goroutines and WaitGroup.
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	for _, chunk := range chunks {
		wg.Add(1)
		go func(c []int) { defer wg.Done(); sortFn(c) }(chunk)
	}
	wg.Wait()
}

// AI (ChatGPT): same prompt and link above; copy input before sorting.
func ConcurrentSort(nums []int) []int {
	copied := append([]int(nil), nums...)
	chunks := SplitChunks(copied, ChunkCount(len(copied)))
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// AI (ChatGPT): same prompt and link above; parse lines and report errors.
func ParseNumbers(text string) ([]int, error) {
	result := make([]int, 0)
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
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
