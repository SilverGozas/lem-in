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

func simpleResidual(links [][2]int, start, end int, residual []linkDesc) residualGraph {
	c := simpleColony(links, start, end)
	res := residualGraph{}
	for _, f := range "rf" {
		for _, n := range c.nodes {
			res.nodes = append(res.nodes, &residualNode{n, len(res.nodes), f == 'f', []*residualLink{}, []*residualLink{}})
		}
	}
	for _, l := range residual {
		from := l.from
		to := l.to
		if from < 0 {
			l.from = -l.from
			from = len(c.nodes) - from
		}
		if to < 0 {
			l.to = -l.to
			to = len(c.nodes) - to
		}
		var orig *link
		for _, ol := range c.nodes[l.from].links {
			if (ol.nodes[0].idx == l.from && ol.nodes[1].idx == l.to) || (ol.nodes[1].idx == l.from && ol.nodes[0].idx == l.to) {
				orig = ol
				break
			}
		}
		res.links = append(res.links, &residualLink{orig, len(res.links), res.nodes[from], res.nodes[to], l.cost})
	}
	res.start = res.nodes[start]
	res.end = res.nodes[end]
	for _, l := range res.links {
		l.from.exits = append(l.from.exits, l)
		l.to.entrances = append(l.to.entrances, l)
	}
	return res
}

func TestFindPath(t *testing.T) {
	tests := []struct {
		links      [][2]int
		start, end int
		residual   []linkDesc
		path       []int
		err        string
	}{
		{
			[][2]int{{1, 2}, {2, 4}, {4, 6}, {6, 8}, {1, 3}, {3, 5}, {5, 7}, {7, 8}, {3, 6}},
			1, 8,
			[]linkDesc{{1, 2, 1}, {2, 4, 1}, {4, 6, 1}, {6, 8, 1}, {1, 3, 1}, {3, 5, 1}, {5, 7, 1}, {7, 8, 1}, {3, 6, 1}, {2, 1, 1}, {4, 2, 1}, {6, 4, 1}, {8, 6, 1}, {3, 1, 1}, {5, 3, 1}, {7, 5, 1}, {8, 7, 1}, {6, 3, 1}},
			[]int{4, 8, 3},
			"",
		},
		{
			[][2]int{{1, 2}, {2, 4}, {4, 6}, {6, 8}, {1, 3}, {3, 5}, {5, 7}, {7, 8}, {3, 6}},
			1, 8,
			[]linkDesc{{8, 6, -1}, {6, 3, -1}, {-6, 3, -1}, {3, 1, -1}, {-3, 1, -1}, {4, -6, 1}, {6, 4, 1}, {5, -3, 1}, {3, 5, 1}, {1, 2, 1}, {2, 1, 1}, {2, 4, 1}, {4, 2, 1}, {5, 7, 1}, {7, 5, 1}, {7, 8, 1}, {8, 7, 1}},
			[]int{0, 1, 2, 8, 5, 6, 7},
			"",
		},
		{
			[][2]int{{1, 2}, {2, 4}, {4, 6}, {6, 8}, {1, 3}, {3, 5}, {5, 7}, {7, 8}, {3, 6}},
			1, 8,
			[]linkDesc{{8, 6, -1}, {6, 4, -1}, {-6, 4, -1}, {4, 2, -1}, {-4, 2, -1}, {2, 1, -1}, {-2, 1, -1}, {8, 7, -1}, {7, 5, -1}, {-7, 5, -1}, {5, 3, -1}, {-5, 3, -1}, {3, 1, -1}, {-3, 1, -1}, {6, -3, 1}, {3, -6, 1}},
			[]int{},
			"",
		},
		{
			[][2]int{{1, 2}, {1, 3}, {2, 4}, {3, 4}},
			1, 4,
			[]linkDesc{{1, 2, -1}, {2, 4, -1}, {4, 3, -1}, {3, 1, 1}},
			[]int{},
			"Negative cycle detected.",
		},
		{ // Regression test: Empty links may interfere with channel size, leading to deadlock
			[][2]int{{1, 2}, {1, 3}, {2, 4}, {3, 4}},
			1, 4,
			[]linkDesc{},
			[]int{},
			"",
		},
	}

	for _, test := range tests {
		g := simpleResidual(test.links, test.start, test.end, test.residual)
		p, e := shortestPath(&g)
		if e != nil && test.err == "" {
			t.Error(e.Error())
			continue
		}
		if e != nil && test.err != "" {
			if test.err != e.Error() {
				t.Error("Wrong error: expected \"" + test.err + "\", got \"" + e.Error() + "\"")
				continue
			}
			continue
		}
		if e == nil && test.err != "" {
			t.Error("Expected error \"" + test.err + "\", got nil")
		}
		if p == nil {
			if len(test.path) == 0 {
				continue
			}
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
