package main

import (
	"advent-of-code-website/solutions/utils"
	"fmt"
	"sort"
	"strconv"
)

func Part1() (int, error) {

	scanner, err := utils.ReadFile("")
	if err != nil {
		return -1, err
	}

	var inventory = make(map[int]int)

	for scanner.Scan() {

		line := scanner.Text()
		var integer, err = strconv.Atoi(line)

		if err != nil {
			fmt.Println("Something done fucked up...")
			return -1, err
		}

		inventory[integer] = inventory[integer] + 1

	}

	sortedKeys := make([]int, 0, len(inventory))
	for k := range inventory {
		sortedKeys = append(sortedKeys, k)
	}

	sort.Slice(sortedKeys, func(i, j int) bool {
		return inventory[sortedKeys[i]] > inventory[sortedKeys[j]]
	})

	output := sortedKeys[0] * sortedKeys[1] * sortedKeys[2]

	return output, nil
}
