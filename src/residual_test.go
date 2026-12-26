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
	"testing"
)

type linkDesc struct {
	from, to, cost int
}

func verifyResidual(g *residualGraph, links []linkDesc) error {
	linkPresent := make([]bool, len(links))
outer:
	for _, l := range g.links {
		from := l.from.node.idx
		to := l.to.node.idx
		if l.from.isFake {
			from = -from
		}
		if l.to.isFake {
			to = -to
		}
		for i, ld := range links {
			if linkPresent[i] {
				continue
			}
			if ld.from == from && ld.to == to && ld.cost == l.cost {
				linkPresent[i] = true
				continue outer
			}
		}
		return fmt.Errorf("Extra link (%d, %d, %d) in residual graph", from, to, l.cost)
	}
	for i, p := range linkPresent {
		if !p {
			return fmt.Errorf("Link %#v not found in residual graph", links[i])
		}
	}
	return nil
}

func flowBuilder(c *colony, paths [][]int) flow {
	f := flow{}
	f.flow = len(paths)
	for _, p := range paths {
		f.saturation += len(p)
		pp := path{}
		for _, l := range p {
			pp.links = append(pp.links, c.links[l])
			pp.cost++
		}
		f.paths = append(f.paths, pp)
	}
	return f
}

func simpleColony(links [][2]int, start, end int) colony {
	max := 0
	for _, l := range links {
		for _, n := range l {
			if n > max {
				max = n
			}
		}
	}
	nlinks := make([][]int, max+1)
	for i, l := range links {
		for _, n := range l {
			nlinks[n] = append(nlinks[n], i)
		}
	}
	return colonyBuilder(
		make([]string, max+1),
		links,
		make([][2]int, max+1),
		nlinks,
		start, end,
	)
}

func runResidual(links [][2]int, start, end int, paths [][]int) (residualGraph, error) {
	c := simpleColony(links, start, end)
	f := flowBuilder(&c, paths)
	return makeResidualGraph(&c, &f)
}

func TestMakeResidual(t *testing.T) {
	tests := []struct {
		links      [][2]int
		start, end int
		paths      [][]int
		res        []linkDesc
	}{
		{
			[][2]int{{1, 2}, {2, 4}, {4, 6}, {6, 8}, {1, 3}, {3, 5}, {5, 7}, {7, 8}, {3, 6}},
			1, 8,
			[][]int{{4, 8, 3}},
			[]linkDesc{{8, 6, -1}, {6, 3, -1}, {-6, 3, -1}, {3, 1, -1}, {-3, 1, -1}, {4, -6, 1}, {6, 4, 1}, {5, -3, 1}, {3, 5, 1}, {1, 2, 1}, {2, 1, 1}, {2, 4, 1}, {4, 2, 1}, {5, 7, 1}, {7, 5, 1}, {7, 8, 1}, {8, 7, 1}},
		},
		{
			[][2]int{{1, 2}, {4, 2}, {4, 6}, {6, 8}, {1, 3}, {5, 3}, {5, 7}, {7, 8}, {6, 3}},
			1, 8,
			[][]int{{4, 8, 3}},
			[]linkDesc{{8, 6, -1}, {6, 3, -1}, {-6, 3, -1}, {3, 1, -1}, {-3, 1, -1}, {4, -6, 1}, {6, 4, 1}, {5, -3, 1}, {3, 5, 1}, {1, 2, 1}, {2, 1, 1}, {2, 4, 1}, {4, 2, 1}, {5, 7, 1}, {7, 5, 1}, {7, 8, 1}, {8, 7, 1}},
		},
	}

	for _, test := range tests {
		g, e := runResidual(test.links, test.start, test.end, test.paths)
		if e != nil {
			t.Error("Got error \"" + e.Error() + "\" when expected nil")
			continue
		}
		e = verifyResidual(&g, test.res)
		if e != nil {
			t.Error(e.Error())
			continue
		}
	}
}
