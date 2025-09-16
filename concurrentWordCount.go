package main

import (
	"bufio"
	"fmt"
	"os"
	"runtime"
	"sort"
	"strings"
	"sync"
)

// wordCountWorker counts word frequencies for a slice of words.
// It normalizes words (lowercase, trims punctuation) and sends
// a frequency map to the results channel.
func wordCountWorker(words []string, results chan<- map[string]int, wg *sync.WaitGroup) {
	defer wg.Done() // signal completion when function ends

	wordCounts := make(map[string]int)
	for _, w := range words {
		// Normalize word: lowercase + remove punctuation + trim spaces
		clean := strings.ToLower(strings.Trim(w, ".,!?;:\"'()[]{}<>"))
		clean = strings.TrimSpace(clean)
		if clean == "" {
			continue
		}
		wordCounts[clean]++
	}

	// Send this worker’s results to the channel
	results <- wordCounts
}

func main() {
	fmt.Println("Enter text (press ENTER twice to finish):")

	// Read multiple lines of input until an empty line is entered
	scanner := bufio.NewScanner(os.Stdin)
	var lines []string
	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) == "" { // stop on empty line
			break
		}
		lines = append(lines, line)
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "Error reading input:", err)
		return
	}

	// Join all lines into one text string
	fullText := strings.Join(lines, " ")
	words := strings.Fields(fullText) // split text into words
	if len(words) == 0 {
		fmt.Println("No words provided.")
		return
	}

	// Decide number of workers: default to CPU count but not more than word count
	numWorkers := runtime.NumCPU()
	if numWorkers < 1 {
		numWorkers = 1
	}
	if len(words) < numWorkers {
		numWorkers = len(words)
	}

	// Compute chunk size (evenly distribute words across workers)
	chunkSize := (len(words) + numWorkers - 1) / numWorkers // ceil division

	results := make(chan map[string]int, numWorkers) // buffered channel
	var wg sync.WaitGroup

	// Split words into chunks and launch workers
	for i := 0; i < len(words); i += chunkSize {
		end := i + chunkSize
		if end > len(words) {
			end = len(words)
		}
		wg.Add(1)
		go wordCountWorker(words[i:end], results, &wg)
	}

	// Close results channel once all workers are done
	go func() {
		wg.Wait()
		close(results)
	}()

	// Merge results from workers into a final frequency map
	finalCounts := make(map[string]int)
	for partial := range results {
		for w, c := range partial {
			finalCounts[w] += c
		}
	}

	// Convert map to slice of pairs for sorting
	type pair struct {
		word  string
		count int
	}
	var pairs []pair
	for w, c := range finalCounts {
		pairs = append(pairs, pair{w, c})
	}

	// Sort by frequency (descending), ties broken alphabetically
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].count == pairs[j].count {
			return pairs[i].word < pairs[j].word
		}
		return pairs[i].count > pairs[j].count
	})

	// Print sorted word counts
	fmt.Println("\nFinal Word Counts (sorted):")
	for _, p := range pairs {
		fmt.Printf("%-20s %d\n", p.word, p.count)
	}
}
