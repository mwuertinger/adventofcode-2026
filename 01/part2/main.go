package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
)

type record struct {
	id    int
	count int
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	ids := make(map[int]int)

	for scanner.Scan() {
		line := scanner.Text()
		id, err := strconv.Atoi(line)
		if err != nil {
			fmt.Printf("invalid number: %v", err)
			return
		}
		ids[id]++
	}

	var sorted []record

	for id, count := range ids {
		sorted = append(sorted, record{id, count})
	}
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].count < sorted[j].count
	})

	fmt.Printf("Top: %d, %d, %d\n", sorted[0], sorted[1], sorted[2])
	fmt.Printf("Product: %d\n", sorted[0].id * sorted[1].id * sorted[2].id)
}
