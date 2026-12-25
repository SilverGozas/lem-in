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

// For making fake colonies for tests
func colonyBuilder(nodes []string, links [][2]int, coords [][2]int, nlinks [][]int, start, end int) colony {
	c := colony{
		make([]*node, len(nodes)),
		make(map[string]*node),
		make([]*link, len(links)),
		nil, nil,
	}
	for i, _ := range c.nodes {
		c.nodes[i] = &node{}
	}
	for i, _ := range c.links {
		c.links[i] = &link{}
	}
	c.start = c.nodes[start]
	c.end = c.nodes[end]
	for i, n := range c.nodes {
		n.idx = i
		n.name = nodes[i]
		n.x, n.y = coords[i][0], coords[i][1]
		n.links = make([]*link, len(nlinks[i]))
		for li, nl := range nlinks[i] {
			n.links[li] = c.links[nl]
		}
		c.nodes[i] = n
		c.nodeMap[nodes[i]] = c.nodes[i]
	}
	for i, l := range c.links {
		l.idx = i
		l.nodes[0] = c.nodes[links[i][0]]
		l.nodes[1] = c.nodes[links[i][1]]
		c.links[i] = l
	}
	return c
}

func TestBadColony(t *testing.T) {
	tests := []struct {
		desc  string
		error string
	}{
		{
			`## start
0 0 0
##end
1 0 0
0-1`,
			"No start room found.",
		},
		{
			`##start
0 0 0
## end
1 0 0
0-1`,
			"No end room found.",
		},
		{
			`##start
0 0 0
##end
1 0 0
0-1
0-2`,
			`Invalid link "0-2" (no such room: "2").`,
		},
	}
	for _, test := range tests {
		_, e := parseColony(test.desc)
		if e == nil {
			t.Error("parseColony(`" + test.desc + "`)\nexpected error: `" + test.error + "`,\ngot nil")
			continue
		}
		if e.Error() != test.error {
			t.Error("parseColony(`" + test.desc + "`)\nexpected error: `" + test.error + "`,\ngot `" + e.Error() + "`")
		}
	}
}

func TestGoodColony(t *testing.T) {
	tests := []struct {
		desc string
		res  colony
	}{
		{
			`##start
0 1 2
##end
1 3 4
0-1`,
			colonyBuilder([]string{"0", "1"}, [][2]int{{0, 1}}, [][2]int{{1, 2}, {3, 4}}, [][]int{{0}, {0}}, 0, 1),
		},
	}
	for _, test := range tests {
		c, e := parseColony(test.desc)
		if e != nil {
			t.Error("parseColony(`" + test.desc + "`)\nexpected colony,\ngot error `" + e.Error() + "`")
			continue
		}
		if !reflect.DeepEqual(test.res, c) {
			t.Error("parseColony(`" + test.desc + "`)\nexpected: " + fmt.Sprintf("%#v", test.res) + ",\ngot: " + fmt.Sprintf("%#v", c))
		}
	}
}
