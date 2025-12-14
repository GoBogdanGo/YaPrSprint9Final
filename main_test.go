package main

import "testing"

// проверка на пустой слайс
func TestGenerateRandomElements_SizeZero(t *testing.T) {
	data := generateRandomElements(0)
	if len(data) != 0 {
		t.Fatalf("ожидали пустой слайс, получили len=%d", len(data))
	}
}

// проверка на отрицательный слайс
func TestGenerateRandomElements_SizeNegative(t *testing.T) {
	data := generateRandomElements(-10)
	if len(data) != 0 {
		t.Fatalf("ожидали пустой слайс, получили len=%d", len(data))
	}
}

// проверка на оответствие размера входного и выходного слайса
func TestGenerateRandomElements_SizeTen(t *testing.T) {
	n := 10
	data := generateRandomElements(n)
	if len(data) != n {
		t.Fatalf("ожидали len=%d, получили len=%d", n, len(data))
	}
}

// проверка на положительность сгенерированных чисел
func TestGenerateRandomElements_AllPositive(t *testing.T) {
	data := generateRandomElements(50)
	for i, v := range data {
		if v <= 0 {
			t.Fatalf("ожидали положительные числа, но data[%d]=%d", i, v)
		}
	}
}

// пустой слайс => максимум должен быть 0
func TestMaximum_EmptySlice(t *testing.T) {
	got := maximum([]int{})
	if got != 0 {
		t.Fatalf("для пустого слайса ожидали 0, получили %d", got)
	}
}

//  один элемент => максимум равен этому элементу
func TestMaximum_OneElement(t *testing.T) {
	got := maximum([]int{7})
	if got != 7 {
		t.Fatalf("ожидали 7, получили %d", got)
	}
}

// проверка на максимум
func TestMaximum_ManyElements(t *testing.T) {
	got := maximum([]int{1, 9, 3, 2})
	if got != 9 {
		t.Fatalf("ожидали 9, получили %d", got)
	}
}
