package main

import "testing"

// Пишите тесты в этом файле
func TestGenerateRandomElements(t *testing.T) {

	size := 10

	result := generateRandomElements(size)

	if len(result) != size {
		t.Error("Длина слайса не подходит")
	}
}

func TestMaximum(t *testing.T) {

	data := []int{3, 6, 4, 3, 1}

	slc := maximum(data)

	result := 9

	if slc != result {
		t.Error("Ошибка слайса")
	}

}
