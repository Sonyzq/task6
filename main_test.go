package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateRandomElements(t *testing.T) {
	// Тест с положительным размером
	result := generateRandomElements(5)
	assert.Len(t, result, 5, "Должно быть сгенерировано 5 элементов")
	// Тест с нулевым размером
	result = generateRandomElements(0)
	assert.Len(t, result, 0, "Должен быть пустой слайс")
	// Тест с отрицательным размером
	result = generateRandomElements(-10)
	assert.Len(t, result, 0, "Должен быть пустой слайс")
}

// TestMaximum тестирует функцию maximum
func TestMaximum(t *testing.T) {
	// Тест с пустым слайсом
	result := maximum([]int{})
	assert.Equal(t, 0, result, "Для пустого слайса должен возвращать 0")

	// Тест с одним элементом
	result = maximum([]int{42})
	assert.Equal(t, 42, result, "Для одного элемента должен возвращать его")

	// Тест с несколькими элементами
	result = maximum([]int{1, 5, 3, 9, 2, 7})
	assert.Equal(t, 9, result, "Максимум должен быть 9")

	// Тест с отрицательными числами
	result = maximum([]int{-5, -2, -9, -1, -7})
	assert.Equal(t, -1, result, "Максимум должен быть -1")
}
