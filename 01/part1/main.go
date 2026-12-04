package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

type record struct {
	id int
	count int
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	ids := make(map[int]int)

	top := [3]record{}

	for scanner.Scan() {
		line := scanner.Text()
		id, err := strconv.Atoi(line)
		if err != nil {
			fmt.Printf("invalid number: %v", err)
			return
		}
		ids[id]++
		insert(&top, id, ids[id])	
	}

	fmt.Printf("Top: %d, %d, %d\n", top[0].id, top[1].id, top[2].id)
	fmt.Printf("Product: %d\n", top[0].id * top[1].id * top[2].id)
}

func insert(r *[3]record, id, count int) {
	if count > r[0].count {
		if id == r[0].id {
			r[0].count++
		} else {
			r[2] = r[1]
			r[1] = r[0]
			r[0] = record{id, count}
		}
	} else if count > r[1].count {
		if id == r[1].id {
			r[1].count++
		} else {
			r[2] = r[1]
			r[1] = record{id, count}
		}
	} else if count > r[2].count {
		if id == r[2].id {
			r[2].count++
		} else {
			r[2] = record{id, count}
		}
	}
//	fmt.Printf("insert(%d, %d) -> %v\n", id, count, r)
}
