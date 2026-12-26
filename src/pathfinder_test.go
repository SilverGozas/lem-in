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
	"testing"
)

func TestFindPath(t *testing.T) {
	tests := []struct {
		links      [][2]int
		start, end int
		paths      [][]int
		residual   []linkDesc
		path       []int
	}{
		{
			[][2]int{{1, 2}, {2, 4}, {4, 6}, {6, 8}, {1, 3}, {3, 5}, {5, 7}, {7, 8}, {3, 6}},
			1, 8,
			[][]int{},
			[]linkDesc{
				{1, 2, 1}, {2, 4, 1}, {4, 6, 1}, {6, 8, 1}, {1, 3, 1}, {3, 5, 1}, {5, 7, 1}, {7, 8, 1}, {3, 6, 1},
				{2, 1, 1}, {4, 2, 1}, {6, 4, 1}, {8, 6, 1}, {3, 1, 1}, {5, 3, 1}, {7, 5, 1}, {8, 7, 1}, {6, 3, 1},
			},
			[]int{4, 8, 3},
		},
		{
			[][2]int{{1, 2}, {2, 4}, {4, 6}, {6, 8}, {1, 3}, {3, 5}, {5, 7}, {7, 8}, {3, 6}},
			1, 8,
			[][]int{{4, 8, 3}},
			[]linkDesc{{8, 6, -1}, {6, 3, -1}, {-6, 3, -1}, {3, 1, -1}, {-3, 1, -1}, {4, -6, 1}, {6, 4, 1}, {5, -3, 1}, {3, 5, 1}, {1, 2, 1}, {2, 1, 1}, {2, 4, 1}, {4, 2, 1}, {5, 7, 1}, {7, 5, 1}, {7, 8, 1}, {8, 7, 1}},
			[]int{0, 1, 2, 8, 5, 6, 7},
		},
	}

	for _, test := range tests {
		g, _ := runResidual(test.links, test.start, test.end, test.paths)
		e := verifyResidual(&g, test.residual)
		if e != nil {
			t.Error(e.Error())
			continue
		}
		p, e := shortestPath(&g)
		if e != nil {
			t.Error(e.Error())
			continue
		}
		if p == nil {
			t.Error("Expected a path, got nil")
			continue
		}
		res := make([]int, len(p.links))
		for i, l := range p.links {
			res[i] = l.idx
		}
		if !reflect.DeepEqual(res, test.path) {
			t.Error(fmt.Sprintf("Wrong path, expected: %#v, got %#v.", test.path, res))
			break
		}
	}
}
