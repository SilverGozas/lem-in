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

func simpleFlowBuilder(c *colony, paths [][]int) flow {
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

func flowCompare(compare, to *flow) error {
	if compare.flow != to.flow {
		return fmt.Errorf("Flows don't match, expected \"%d\", got \"%d\"", to.flow, compare.flow)
	}
	if compare.saturation != to.saturation {
		return fmt.Errorf("Saturations don't match, expected \"%d\", got \"%d\"", to.saturation, compare.saturation)
	}
	if len(compare.paths) != len(to.paths) {
		return fmt.Errorf("Path amounts don't match, expected \"%d\", got \"%d\"", len(to.paths), len(compare.paths))
	}
outer:
	for _, p := range to.paths {
		for _, pc := range compare.paths {
			if p.links[0] == pc.links[0] {
				if !reflect.DeepEqual(p, pc) {
					return fmt.Errorf("Paths don't match, expected %#v, got %#v", p, pc)
				}
				continue outer
			}
		}
		return fmt.Errorf("Path has no counterpart %#v", p)
	}
	return nil
}

func TestPathsToFlow(t *testing.T) {
	tests := []struct {
		links      [][2]int
		start, end int
		paths      [][]int
		flow       [][]int
	}{
		{
			[][2]int{{1, 2}, {2, 4}, {4, 6}, {6, 8}, {1, 3}, {3, 5}, {5, 7}, {7, 8}, {3, 6}},
			1, 8,
			[][]int{{4, 8, 3}},
			[][]int{{4, 8, 3}},
		},
		{
			[][2]int{{1, 2}, {2, 4}, {4, 6}, {6, 8}, {1, 3}, {3, 5}, {5, 7}, {7, 8}, {3, 6}},
			1, 8,
			[][]int{{4, 8, 3}, {0, 1, 2, 8, 5, 6, 7}},
			[][]int{{0, 1, 2, 3}, {4, 5, 6, 7}},
		},
	}

	for _, test := range tests {
		c := simpleColony(test.links, test.start, test.end)
		f, e := pathsToFlow(&c, simpleFlowBuilder(&c, test.paths).paths)
		if e != nil {
			t.Error(e.Error())
		}
		cf := simpleFlowBuilder(&c, test.flow)
		comp := flowCompare(&f, &cf)
		if comp != nil {
			t.Error(comp.Error())
		}
	}
}

func TestFindFlows(t *testing.T) {
	tests := []struct {
		links      [][2]int
		start, end int
		flows       [][][]int
	}{
		{
			[][2]int{{1, 2}, {2, 4}, {4, 6}, {6, 8}, {1, 3}, {3, 5}, {5, 7}, {7, 8}, {3, 6}},
			1, 8,
			[][][]int{{{4, 8, 3}}, {{0, 1, 2, 3}, {4, 5, 6, 7}}},
		},
	}

	for _, test := range tests {
		c := simpleColony(test.links, test.start, test.end)
		f, e := findEveryBestFlow(&c)
		if e != nil {
			t.Error(e.Error())
			continue
		}
		if len(f) != len(test.flows) {
			t.Errorf("Flow amounts don't match, expected \"%d\", got \"%d\"", len(test.flows), len(f))
		}
		for i, ff := range f {
			cf := simpleFlowBuilder(&c, test.flows[i])
			comp := flowCompare(&ff, &cf)
			if comp != nil {
				t.Error(comp.Error())
			}
		}
	}
}
