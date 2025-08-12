package main

import (
	"errors"
	"fmt"
)

func main() {
	m := []int{2, 1, 5, 7, 4, 3, 2, 3}

	arr, err := bubble_sort(m)

	if err != nil {
		fmt.Print(arr)
	} else {
		fmt.Print(err)
	}

}

func bubble_sort(m []int) ([]int, error) {
	for i := 0; i < len(m); i++ {
		for j := 0; j < len(m)-1; j++ {
			if m[j] > m[j+1] {
				m[j], m[j+1] = m[j+1], m[j]
			}
		}
	}
	return m, errors.New("error")
}
