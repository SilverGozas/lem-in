// lem-in: Program for finding the fastest way to move ants through a colony
//
// Copyright (C) 2026 Silver Golovastenko <silver@gozas.me>
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, ori
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

func generateColonyMovements(colString string, ants int) (string, error) {
	c, e := parseColony(colString)
	if e != nil {
		return "", e
	}
	f, e := findBestFlow(&c)
	if e != nil {
		return "", e
	}
	if f.flow == 0 {
		return "", fmt.Errorf("No available path from the start to the end.")
	}
	t, e := generateTurns(&c, &f, ants)
	if e != nil {
		return "", e
	}
	return formatTurns(&t)
}

func getInput(args []string) (string, error) {
	var e error
	f := os.Stdin
	if len(args) > 0 {
		f, e = os.Open(args[0])
	}
	if e != nil {
		return "", e
	}
	input, e := io.ReadAll(f)
	if e != nil {
		return "", e
	}
	return string(input), nil
}

func parseInput(input string) (string, int, error) {
	fields := strings.SplitN(input, "\n", 2)
	if len(fields) != 2 {
		return "", 0, fmt.Errorf("Expected number of ants followed by colony description.")
	}
	ants, e := strconv.Atoi(fields[0])
	if e != nil {
		return "", 0, fmt.Errorf("The first line must only contain the number of ants.")
	}
	if ants < 1 {
		return "", 0, fmt.Errorf("The amount of ants must be a positive non-zero integer.")
	}
	return fields[1], ants, nil
}

func runLemIn(args []string) (string, error) {
	input, e := getInput(args)
	if e != nil {
		return "", e
	}
	colString, ants, e := parseInput(input)
	if e != nil {
		return "", e
	}
	movements, e := generateColonyMovements(colString, ants)
	if e != nil {
		return "", e
	}
	return input + "\n" + movements, nil
}

func main() {
	res, e := runLemIn(os.Args[1:])
	if e != nil {
		fmt.Println("ERROR: invalid data format: " + e.Error())
		os.Exit(1)
	}
	fmt.Println(res)
}
