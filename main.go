package main

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	if size == 0 || size < 0 {
		return nil
	}

	slice := make([]int, size)
	for i := range slice {
		slice[i] = rand.IntN(1000-100+1) + 100
	}
	return slice
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return -1
	}

	max := data[0]

	for i := range data {
		if data[i] > max {
			max = data[i]
		}
	}

	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	var mu sync.Mutex
	var wg sync.WaitGroup

	maxValues := make([]int, 0, CHUNKS)
	len := len(data) / CHUNKS

	for i := 0; i < CHUNKS; i++ {
		wg.Add(1)
		start := len * i
		end := len + start

		go func(slice []int) {
			defer wg.Done()
			max := slice[0]

			for i := range slice {
				if slice[i] > max {
					max = slice[i]
				}
			}
			mu.Lock()
			maxValues = append(maxValues, max)
			mu.Unlock()

		}(data[start:end])
	}
	wg.Wait()

	return maximum(maxValues)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	slice := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	startTime := time.Now()
	max := maximum(slice)
	elapsed := time.Since(startTime)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков", CHUNKS)
	startTime = time.Now()
	max = maxChunks(slice)
	elapsed = time.Since(startTime)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
