package main

import (
	"advent-of-code-website/solutions/utils"
)

func Part1() (int, error) {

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
		for _, el := range line {
			diff := roygbv[el] - roygbv[pos]
			if diff <= 0 {
				diff = 6 - utils.AbsInt(diff)
			}
			count += diff
			pos = el
		}
	}

	return count, nil
}
