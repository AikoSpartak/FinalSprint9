package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

var wg sync.WaitGroup

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	// ваш код здесь

	num := make([]int, 0, size)

	if size <= 0 {
		return []int{}
	}

	rnd := rand.NewSource(time.Now().Unix())
	r := rand.New(rnd)

	for i := 0; i < size; i++ {
		num = append(num, r.Int())
	}

	return num
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	// ваш код здесь
	if len(data) == 0 {
		return 0
	}

	max := data[0]
	for i, v := range data {
		if v > max {
			max = data[i]
		}
	}

	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	// ваш код здесь

	sliceSize := len(data) / CHUNKS

	maxSlize := make([]int, CHUNKS)

	for i := 0; i < CHUNKS; i++ {

		start := sliceSize * i
		end := start + sliceSize

		partSlice := data[start:end]

		wg.Add(1)

		go func(m int, p []int) {

			defer wg.Done()

			maxGo := maximum(p)

			maxSlize[m] = maxGo

		}(i, partSlice)

	}

	wg.Wait()

	maxNum := maximum(maxSlize)

	return maxNum
}

func main() {

	fmt.Printf("Генерируем %d целых чисел", SIZE)
	// ваш код здесь
	generation := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	// ваш код здесь

	timeGen := time.Now()
	max := maximum(generation)
	elapsed := time.Since(timeGen)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed.Microseconds())

	fmt.Printf("Ищем максимальное значение в %d потоков", CHUNKS)
	// ваш код здесь
	timeGen = time.Now()
	max = maxChunks(generation)
	elapsed = time.Since(timeGen)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed.Microseconds())
}
