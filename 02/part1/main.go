package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	waypoints := map[rune]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}

	n := len(waypoints)

	pos := 0

	buf, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Printf("failed to read stdin: %v", err)
		return
	}

	program := string(buf)
	program = strings.Trim(program, " \n")

	for i, r := range program {
		target, ok := waypoints[r]
		if !ok {
			fmt.Printf("invalid waypoint %v at pos %d\n", r, i)
			return
		}
		current := pos % len(waypoints)
		distance := (((target - current) % n) + n) % n
		if distance == 0 {
			distance = len(waypoints)
		}
		fmt.Printf("%v: pos=%d, current=%d, distance=%d ==> %d\n", string(rune(r)), pos, current, distance, pos+distance)
		pos += distance
	}

	fmt.Printf("final pos: %d", pos)
}

// current = 0	r = 'r'	==> distance = 6
// current = 1	r = 'r' ==> distance = 5
