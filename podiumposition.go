package main

import (
	"fmt"
)

func PodiumPosition(podium [][]string) [][]string {
	for j := 1; j < len(podium); j++ {
		for i := 0; i < len(podium)-j; i++ {
			if podium[i][0] > podium[i+1][0] {
				podium[i][0], podium[i+1][0] = podium[i+1][0], podium[i][0]
			}
		}
	}
	return podium
}

func main() {
	p4 := []string{"4th Place"}
	p3 := []string{"3rd Place"}
	p2 := []string{"2nd Place"}
	p1 := []string{"1st Place"}

	position := [][]string{p4, p3, p2, p1}
	fmt.Println(PodiumPosition(position))
}
