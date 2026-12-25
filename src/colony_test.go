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
	for i := range c.nodes {
		c.nodes[i] = &node{}
	}
	for i := range c.links {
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
1 0 0
0-1`,
			"Two rooms can not have the same name (1).",
		},
		{
			`##start
0 0 0
##end
1 0 0
0-1
0-2`,
			`Invalid link "0-2" (no room named "2").`,
		},
		{
			`##start
0 0 0
##end
1 0 0
0-1
2-0`,
			`Invalid link "2-0" (no room named "2").`,
		},
		{
			`##start
0 0 0
##end
1 0 0
0-1
1-0`,
			`Duplicate links (1-0) are not allowed.`,
		},
		{
			`##start
0 0 0
##end
1 0 0
0-1
0-0`,
			`Links may not connect to the same room at both ends (0-0).`,
		},
		{
			`##start
##start
0 0 0
##end
1 0 0
0-1`,
			`The line after the "##start" directive is not a valid room (##start).`,
		},
		{
			`##start
0 0 0
##end
##start
1 0 0
0-1`,
			`The line after the "##end" directive is not a valid room (##start).`,
		},
		{
			`##start
0 0 abacaba
##end
1 0 0
0-1`,
			`The line after the "##start" directive is not a valid room (0 0 abacaba).`,
		},
		{
			`##start
0 henlow 0
##end
1 0 0
0-1`,
			`The line after the "##start" directive is not a valid room (0 henlow 0).`,
		},
		{
			`##start
0 0 0
##end
1 0
0-1`,
			`The line after the "##end" directive is not a valid room (1 0).`,
		},
		{
			`##start
0 0 0
##end
1 0 0
0-1
##start`,
			`The "##start" directive must be in the room list.`,
		},
		{
			`##start
0 0 0
##end
1 0 0
0-1
##end`,
			`The "##end" directive must be in the room list.`,
		},
		{
			`##start
0 0 0
##end
1 0 0
##start
2 0 0
0-1`,
			`There should only be one "##start" directive.`,
		},
		{
			`##start
0 0 0
##end
1 0 0
##end
2 0 0
0-1`,
			`There should only be one "##end" directive.`,
		},
		{
			`##start
0 0 0
##end
1 0 0
0-1
hiiii`,
			`Line "hiiii" is not a valid link.`,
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
		{
			`##start
1 23 3
2 16 7
#comment
3 16 3
4 16 5
5 9 3
6 1 5
7 4 8
##end
0 9 5
0-4
0-6
1-3
4-3
5-2
3-5
#another comment
4-2
2-1
7-6
7-2
7-4
6-5`,
			colonyBuilder([]string{"1", "2", "3", "4", "5", "6", "7", "0"},
				[][2]int{{7, 3}, {7, 5}, {0, 2}, {3, 2}, {4, 1}, {2, 4}, {3, 1}, {1, 0}, {6, 5}, {6, 1}, {6, 3}, {5, 4}},
				[][2]int{{23, 3}, {16, 7}, {16, 3}, {16, 5}, {9, 3}, {1, 5}, {4, 8}, {9, 5}},
				[][]int{{2, 7}, {4, 6, 7, 9}, {2, 3, 5}, {0, 3, 6, 10}, {4, 5, 11}, {1, 8, 11}, {8, 9, 10}, {0, 1}}, 0, 7),
		},
		{
			`##start
richard 0 6
gilfoyle 6 3
erlich 9 6
dinish 6 9
jimYoung 11 7
##end
peter 14 6
richard-dinish
dinish-jimYoung
richard-gilfoyle
gilfoyle-peter
gilfoyle-erlich
richard-erlich
erlich-jimYoung
jimYoung-peter`,
			colonyBuilder([]string{"richard", "gilfoyle", "erlich", "dinish", "jimYoung", "peter"},
				[][2]int{{0, 3}, {3, 4}, {0, 1}, {1, 5}, {1, 2}, {0, 2}, {2, 4}, {4, 5}},
				[][2]int{{0, 6}, {6, 3}, {9, 6}, {6, 9}, {11, 7}, {14, 6}},
				[][]int{{0, 2, 5}, {2, 3, 4}, {4, 5, 6}, {0, 1}, {1, 6, 7}, {3, 7}}, 0, 5),
		},
		{
			`##start
0 0 3
2 2 5
3 4 0
##end
1 8 3
0-2
2-3
3-1`,
			colonyBuilder([]string{"0", "2", "3", "1"},
				[][2]int{{0, 1}, {1, 2}, {2, 3}},
				[][2]int{{0, 3}, {2, 5}, {4, 0}, {8, 3}},
				[][]int{{0}, {0, 1}, {1, 2}, {2}}, 0, 3),
		},
		{
			`##start
0 2 0
1 4 1
2 6 0
##end
3 5 3
0-1
0-3
1-2
3-2`,
			colonyBuilder([]string{"0", "1", "2", "3"},
				[][2]int{{0, 1}, {0, 3}, {1, 2}, {3, 2}},
				[][2]int{{2, 0}, {4, 1}, {6, 0}, {5, 3}},
				[][]int{{0, 1}, {0, 2}, {2, 3}, {1, 3}}, 0, 3),
		},
		{
			`#rooms
##start
start 0 3
##end
end 10 1
C0 1 0
C1 2 0
C2 3 0
C3 4 0
I4 5 0
I5 6 0
A0 1 2
A1 2 1
A2 4 1
B0 1 4
B1 2 4
E2 6 4
D1 6 3
D2 7 3
D3 8 3
H4 4 2
H3 5 2
F2 6 2
F3 7 2
F4 8 2
G0 1 5
G1 2 5
G2 3 5
G3 4 5
G4 6 5
H3-F2
H3-H4
H4-A2
start-G0
G0-G1
G1-G2
G2-G3
G3-G4
G4-D3
start-A0
A0-A1
A0-D1
A1-A2
A1-B1
A2-end
A2-C3
start-B0
B0-B1
B1-E2
start-C0
C0-C1
C1-C2
C2-C3
C3-I4
D1-D2
D1-F2
D2-E2
D2-D3
D2-F3
D3-end
F2-F3
F3-F4
F4-end
I4-I5
I5-end`,
			colonyBuilder([]string{"start", "end", "C0", "C1", "C2", "C3", "I4", "I5", "A0", "A1", "A2", "B0", "B1", "E2", "D1", "D2", "D3", "H4", "H3", "F2", "F3", "F4", "G0", "G1", "G2", "G3", "G4"},
				[][2]int{{18, 19}, {18, 17}, {17, 10}, {0, 22}, {22, 23}, {23, 24}, {24, 25}, {25, 26}, {26, 16}, {0, 8}, {8, 9}, {8, 14}, {9, 10}, {9, 12}, {10, 1}, {10, 5}, {0, 11}, {11, 12}, {12, 13}, {0, 2}, {2, 3}, {3, 4}, {4, 5}, {5, 6}, {14, 15}, {14, 19}, {15, 13}, {15, 16}, {15, 20}, {16, 1}, {19, 20}, {20, 21}, {21, 1}, {6, 7}, {7, 1}},
				[][2]int{{0, 3}, {10, 1}, {1, 0}, {2, 0}, {3, 0}, {4, 0}, {5, 0}, {6, 0}, {1, 2}, {2, 1}, {4, 1}, {1, 4}, {2, 4}, {6, 4}, {6, 3}, {7, 3}, {8, 3}, {4, 2}, {5, 2}, {6, 2}, {7, 2}, {8, 2}, {1, 5}, {2, 5}, {3, 5}, {4, 5}, {6, 5}},
				[][]int{{3, 9, 16, 19}, {14, 29, 32, 34}, {19, 20}, {20, 21}, {21, 22}, {15, 22, 23}, {23, 33}, {33, 34}, {9, 10, 11}, {10, 12, 13}, {2, 12, 14, 15}, {16, 17}, {13, 17, 18}, {18, 26}, {11, 24, 25}, {24, 26, 27, 28}, {8, 27, 29}, {1, 2}, {0, 1}, {0, 25, 30}, {28, 30, 31}, {31, 32}, {3, 4}, {4, 5}, {5, 6}, {6, 7}, {7, 8}}, 0, 1),
		},
		{
			`##start
start 1 6
0 4 8
o 6 8
n 6 6
e 8 4
t 1 9
E 5 9
a 8 9
m 8 6
h 4 6
A 5 2
c 8 1
k 11 2
##end
end 11 6
start-t
n-e
a-m
A-c
0-o
E-a
k-end
start-h
o-n
m-end
t-E
start-0
h-A
e-end
c-k
n-m
h-n`,
			colonyBuilder(
				[]string{"start", "0", "o", "n", "e", "t", "E", "a", "m", "h", "A", "c", "k", "end"},
				[][2]int{{0, 5}, {3, 4}, {7, 8}, {10, 11}, {1, 2}, {6, 7}, {12, 13}, {0, 9}, {2, 3}, {8, 13}, {5, 6}, {0, 1}, {9, 10}, {4, 13}, {11, 12}, {3, 8}, {9, 3}},
				[][2]int{{1, 6}, {4, 8}, {6, 8}, {6, 6}, {8, 4}, {1, 9}, {5, 9}, {8, 9}, {8, 6}, {4, 6}, {5, 2}, {8, 1}, {11, 2}, {11, 6}},
				[][]int{{0, 7, 11}, {4, 11}, {4, 8}, {1, 8, 15, 16}, {1, 13}, {0, 10}, {5, 10}, {2, 5}, {2, 9, 15}, {7, 12, 16}, {3, 12}, {3, 14}, {6, 14}, {6, 9, 13}},
				0, 13,
			),
		},
		{
			`4 5 4
##start
0 1 4
1 3 6
##end
5 6 4
2 3 4
3 3 1
0-1
2-4
1-4
0-2
4-5
3-0
4-3`,
			colonyBuilder(
				[]string{"4", "0", "1", "5", "2", "3"},
				[][2]int{{1, 2}, {4, 0}, {2, 0}, {1, 4}, {0, 3}, {5, 1}, {0, 5}},
				[][2]int{{5, 4}, {1, 4}, {3, 6}, {6, 4}, {3, 4}, {3, 1}},
				[][]int{{1, 2, 4, 6}, {0, 3, 5}, {0, 2}, {4}, {1, 3}, {5, 6}},
				1, 3,
			),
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
