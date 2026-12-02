package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

// roygbv (red,orange,yellow,green,blue,violet)

const colors = "roygbv"

func clridx(ch rune) int {
	for i, c := range colors {
		if c == ch {
			return i
		}
	}
	return -1
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	// scanner.Buffer(make([]byte, 64*1024), 10*1024*1024)
	var counts [6]int
	remaining := 0
	for scanner.Scan() {
		for _, ch := range scanner.Text() {
			idx := clridx(ch)
			if idx == -1 {
				continue
			}
			counts[idx]++
			remaining++
		}
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
	curr := 0
	totaltravel := 0
	// for scanner.Scan() {
	// 	for _, ch := range scanner.Text() {
	// 		target := clridx(ch)
	// 		if target == -1 {
	// 			continue
	// 		}
	// 		dist := target - curr
	// 		if dist <= 0 {
	// 			dist += 6
	// 		}
	// 		totaltravel += dist
	// 		curr = target
	// 	}
	// }
	// if err := scanner.Err(); err != nil {
	// 	log.Fatal(err)
	// }

	// for part2
	for remaining > 0 {
		bestcolor := -1
		bestdist := -1
		for color := range 6 {
			if counts[color] == 0 {
				continue
			}
			dist := color - curr
			if dist <= 0 {
				dist += 6
			}
			if dist > bestdist {
				bestdist = dist
				bestcolor = color
			}
		}
		totaltravel += bestdist
		counts[bestcolor]--
		curr = bestcolor
		remaining--
	}
	fmt.Println(totaltravel)
}
