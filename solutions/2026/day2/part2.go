package main

import (
	"advent-of-code-website/solutions/utils"
	"cmp"
	"fmt"
	"slices"
)

func Part2() (int, error) {

	scanner, err := utils.ReadFile("")
	if err != nil {
		return -1, err
	}

	roygbv := make(map[rune]int)

	for i, el := range "roygbv" {
		roygbv[el] = i
	}

	count := 0
	pos := 'r'

	for scanner.Scan() {
		line := scanner.Text()

		// create ordered string
		// order all chars in
		// input string by "rvbgyo"
		slice := []rune(line)
		slices.SortFunc(slice, func(i, j rune) int {
			a := roygbv[i]
			b := roygbv[j]
			if a == 0 {
				a = 6
			}
			if b == 0 {
				b = 6
			}
			return cmp.Compare(b, a)
		})

		for _, el := range slice {
			diff := roygbv[el] - roygbv[pos]
			if diff <= 0 {
				diff = 6 - utils.AbsInt(diff)
			}
			count += diff
			pos = el
		}
		fmt.Println(count)
	}

	return count, nil
}
