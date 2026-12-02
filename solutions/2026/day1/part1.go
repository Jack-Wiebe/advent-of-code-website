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

	var gizmos = make(map[int]int)

	for scanner.Scan() {

		line := scanner.Text()
		var integer, err = strconv.Atoi(line)

		if err != nil {
			fmt.Println("Something done fucked up...")
			return -1, err
		}

		gizmos[integer] = gizmos[integer] + 1

	}

	sortedKeys := make([]int, 0, len(gizmos))
	for k := range gizmos {
		sortedKeys = append(sortedKeys, k)
	}

	sort.Slice(sortedKeys, func(i, j int) bool {
		return gizmos[sortedKeys[i]] > gizmos[sortedKeys[j]]
	})

	output := sortedKeys[0] * sortedKeys[1] * sortedKeys[2]

	return output, nil
}
