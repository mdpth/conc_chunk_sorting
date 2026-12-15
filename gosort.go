// Matilde Purina 251ADB141
// Resources used: <every AI tool, website and book you used; details in comments where you used them>
// https://stackoverflow.com/questions/19230191/convert-an-integer-to-a-float-number - function ChunkCount

// https://chatgpt.com/share/6b1fe5e6-1f38-83eb-bc8c-10bc488e9d71 - function SplitChunks
// prompt:
// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
// func SplitChunks(nums []int, k int) [][]int {
// dont write code, but give step by step how to do this. i understand i need the min chunk size and
// remainder but how do i use the remainder & cut chunks out of num

// https://stackoverflow.com/questions/16248241/concatenate-two-slices-in-go - function MergeTwo
// https://stackoverflow.com/questions/53802912/mergesort-algorithm-with-goroutines-questions - function SortChunks
// https://www.geeksforgeeks.org/go-language/how-to-trim-a-string-in-golang/ - function ParseNumbers
// https://go-start.vercel.app/en/chapter-2-primitive-types-variables-and-basic-syntax/2-7-number-parsing/ - function ParseNumbers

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
	StudentName    = "Matilde"
	StudentSurname = "Purina"
	StudentID      = "251ADB141"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
func ChunkCount(n int) int {
	f := float64(n)
	mCmS := math.Ceil(math.Sqrt(f))
	i := int(mCmS)
	if i < 4 {
		return 4
	}
	return i
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
func SplitChunks(nums []int, k int) [][]int {
	core := len(nums) / k  //min chunk size
	other := len(nums) % k //leftover from core

	chunk := make([][]int, k) //slice, one per chunk

	startIndex := 0
	for i := 0; i < k; i++ {
		size := core   //min size
		if i < other { // other chunk take leftover num each, larger first
			size++
		}
		end := startIndex + size
		chunk[i] = nums[startIndex:end] //current chunk cut out of nums
		startIndex += size
	}
	return chunk
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
func MergeTwo(a, b []int) []int {
	lengths := len(a) + len(b)
	slice := make([]int, 0, lengths)

	s, n := 0, 0 // s for a, n for b

	for s < len(a) && n < len(b) {
		if a[s] <= b[n] {
			slice = append(slice, a[s])
			s++
		} else {
			slice = append(slice, b[n])
			n++
		}
	}

	slice = append(slice, a[s:]...)
	slice = append(slice, b[n:]...)

	return slice
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
	slice := []int{} //merged, sorted slice; empty

	for i := range chunks {
		slice = MergeTwo(slice, chunks[i])
	}

	return slice
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var waitG sync.WaitGroup //goroutine

	for i := range chunks {
		waitG.Add(1) //wait for 1 more
		go func() {
			defer waitG.Done() //finished
			sortFn(chunks[i])  //sorted with sortFn
		}()
	}
	waitG.Wait()
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	slice := make([]int, len(nums))
	copy(slice, nums)

	chunksNeeded := ChunkCount(len(nums))
	chunks := SplitChunks(slice, chunksNeeded)

	SortChunks(chunks, SortChunk)

	sortedSlice := MergeAll(chunks)

	return sortedSlice
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	allLines := strings.Split(text, "\n") //turned into lines
	nums := []int{}

	for i := range allLines {
		line := strings.TrimSpace(allLines[i])
		if line == "" {
			continue //skip blnak lines
		}

		number, invalid := strconv.Atoi(line) //create a number from text
		if invalid != nil {
			lineNumber := i + 1
			return nil, fmt.Errorf("line %d: invalid number %q", lineNumber, line)
		}
		nums = append(nums, number) //valid nubmer
	}
	return nums, nil //if no error
}
