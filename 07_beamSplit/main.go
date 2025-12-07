package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
)

var inputPath = "./07_beamSplit/input.txt"
var lineSeparator = []byte("\r\n")
var startMark = []byte("S")

func main() {
	data, err := os.ReadFile(inputPath)
	if err != nil {
		log.Fatalf("unable to read input file")
	}

	beamMap := make(map[int]int, 256)
	lineLength := bytes.Index(data, lineSeparator) + len(lineSeparator)
	beamStart := bytes.Index(data, startMark)
	beamMap[beamStart] = 1
	lineStartIdx := lineLength * 2
	for lineStartIdx < len(data) {
		for i, v := range data[lineStartIdx : lineStartIdx+lineLength-len(lineSeparator)] {
			if num, hasBeam := beamMap[i]; hasBeam && v == '^' {
				beamMap[i-1] += num
				beamMap[i+1] += num
				delete(beamMap, i)
			}
		}
		lineStartIdx += lineLength * 2
	}

	sumPaths := 0
	for _, v := range beamMap {
		sumPaths += v
	}

	fmt.Println(sumPaths, "paths found")
}
