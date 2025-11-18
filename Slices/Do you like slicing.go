package main

import (
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
)

func main() {
	n := rand.IntN(21)
	fmt.Println(n)
	number, err := CreateSlice(n)
	fmt.Println(number)
	if err == nil {
		fmt.Println(FilterSlice(number))
	}

	//	MaxSumWithNegative(number, 3)
	res := SortByParity(number)
	fmt.Println(res)
}

// принимает целое число n и возвращает слайс случайных целых чисел от -10 до 10 включительно, длиной в n
func CreateSlice(n int) ([]int, error) {
	if n < 0 {
		return []int{0}, errors.New("Отрицательное количество элекментов")
	}

	res := make([]int, 0, n)

	for range n {
		res = append(res, rand.IntN(21)-10)
	}
	return res, nil
}

//	принимает слайс целых чисел и возвращает новый слайс, который будет содержать только те числа,
//
// которые соответствуют следующим условиям:
// Перед числом, которое войдет в слайс с результатом, должно стоять число больше (в переданном в функцию слайсе).
// Число должно делиться без остатка на одно из чисел: 2, 5, 6, 9.
func FilterSlice(numbers []int) []int {
	res := make([]int, 0)
	for i := 0; i < len(numbers)-1; i++ {
		if numbers[i] > numbers[i+1] &&
			(numbers[i]%2 == 0 || numbers[i]%5 == 0 ||
				numbers[i]%6 == 0 || numbers[i]%9 == 0) {
			res = append(res, numbers[i+1])
		}
	}
	return res
}

// принимает слайс целых чисел и целое число k. Она должна вернуть новый слайс, который будет содержать значения подслайса длиной k,
// который имеет максимальную сумму и содержит хотя бы одно отрицательное число.
func MaxSumWithNegative(numbers []int, k int) []int {
	var res []int
	totalSum := math.MinInt
	for i := 0; i < len(numbers)-k+1; i++ {
		subslice := numbers[i : i+k]
		flag := false
		sum := 0
		for _, val := range subslice {
			flag = slices.Min(subslice) < 0
			if !flag {
				break
			}
			sum += val
		}

		if sum > totalSum {
			totalSum = sum
			res = subslice
		}
	}
	return res
}

// Четные числа в слайсе должны быть в начале, отсортированы по убыванию,
// а нечетные в конце слайса и отсортированы по возрастанию.
func SortByParity(numbers []int) []int {
	var enen []int
	var uneven []int

	for _, val := range numbers {
		if val%2 == 0 {
			enen = append(enen, val)
		} else {
			uneven = append(uneven, val)
		}
	}

	slices.SortFunc(enen, func(a, b int) int {
		return b - a
	})

	slices.SortFunc(uneven, func(a, b int) int {
		return a - b
	})

	return append(enen, uneven...)
}
