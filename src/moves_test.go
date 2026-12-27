// lem-in: Program for finding the fastest way to move ants through a colony
//
// Copyright (C) 2026 Silver Golovastenko <silver@gozas.me>
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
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
	"reflect"
	"strings"
	"testing"
)

type testMoveDesc struct {
	turn int
	node string
}

func parseMoves(moves string) ([]string, [][]testMoveDesc, error) {
	turns := make(map[string][]testMoveDesc)
	for t, moveLine := range strings.Split(moves, "\n") {
		for _, move := range strings.Split(moveLine, " ") {
			fields := strings.SplitN(move, "-", 2)
			if len(fields) != 2 {
				return []string{}, [][]testMoveDesc{}, fmt.Errorf("Not a valid move: %s", move)
			}
			turn, ok := turns[fields[0]]
			if !ok {
				turn = []testMoveDesc{}
			}
			turn = append(turn, testMoveDesc{t, fields[1]})
			turns[fields[0]] = turn
		}
	}
	ants := []string{}
	resm := [][]testMoveDesc{}
	for ant, move := range turns {
		ants = append(ants, ant)
		resm = append(resm, move)
	}
	return ants, resm, nil
}

func verifyMoves(got, expected string) error {
	ants, moves, e := parseMoves(got)
	if e != nil {
		return e
	}
	antsExp, movesExp, e := parseMoves(expected)
	if e != nil {
		return e
	}
	if len(ants) != len(antsExp) {
		return fmt.Errorf("Ants do not match:\nexpected:\n%#v\ngot:\n%#v", antsExp, ants)
	}
	hasAnt := make([]bool, len(ants))
outer:
	for _, a := range ants {
		for i, ae := range antsExp {
			if hasAnt[i] {
				continue
			}
			if a == ae {
				hasAnt[i] = true
				continue outer
			}
		}
		return fmt.Errorf("Unexpected ant: %s", a)
	}
	if len(moves) != len(movesExp) {
		return fmt.Errorf("Moves do not match:\nexpected:\n%#v\ngot:\n%#v", movesExp, moves)
	}
	hasMove := make([]bool, len(moves))
moves:
	for _, m := range moves {
		for i, me := range movesExp {
			if hasMove[i] {
				continue
			}
			if reflect.DeepEqual(m, me) {
				hasMove[i] = true
				continue moves
			}
		}
		return fmt.Errorf("Unexpected move: %#v", m)
	}
	return nil
}

func TestMovesGen(t *testing.T) {
	tests := []struct {
		names            []string
		links            [][2]int
		start, end, ants int
		flow             [][]int
		expect           string
	}{
		{
			[]string{"julia", "peter"},
			[][2]int{{1, 2}},
			1, 2, 5,
			[][]int{{0}},
			`L1-peter
L2-peter
L3-peter
L4-peter
L5-peter`,
		},
		{
			[]string{"0", "1", "2", "3", "4", "5"},
			[][2]int{{1, 2}, {3, 5}, {2, 5}, {1, 3}, {5, 6}, {4, 1}, {5, 4}},
			1, 6, 4,
			[][]int{{0, 2, 4}},
			`L1-1
L1-4 L2-1
L1-5 L2-4 L3-1
L2-5 L3-4 L4-1
L3-5 L4-4
L4-5`,
		},
	}

	for _, test := range tests {
		c := simpleColony(test.links, test.start, test.end)
		f := simpleFlowBuilder(&c, test.flow)
		for i := range c.nodes[1:] {
			c.nodes[i+1].name = test.names[i]
		}
		m, e := generateTurns(&c, &f, test.ants)
		if e != nil {
			t.Error(e.Error())
			continue
		}
		s, e := formatTurns(&m)
		if e != nil {
			t.Error(e.Error())
			continue
		}
		e = verifyMoves(s, test.expect)
		if e != nil {
			t.Error(e.Error())
			continue
		}
	}
}
