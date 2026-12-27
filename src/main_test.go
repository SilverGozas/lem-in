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
	"strings"
	"testing"
)

func TestLemIn(t *testing.T) {
	tests := []struct {
		fname string
		res   string
		err   string
	}{
		{
			"../audit/example00.txt",
			`4
##start
0 0 3
2 2 5
3 4 0
##end
1 8 3
0-2
2-3
3-1

L1-2
L1-3 L2-2
L1-1 L2-3 L3-2
L2-1 L3-3 L4-2
L3-1 L4-3
L4-1`,
			"",
		},
		{
			"../audit/example01.txt",
			`10
##start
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
h-n

L1-h L3-t L2-0
L1-n L6-h L3-E L5-t L2-o L4-0
L1-e L3-a L9-h L5-E L2-n L6-A L8-t L4-o
L1-end L2-e L3-m L5-a L6-c L7-h L8-E L4-n L9-A
L2-end L3-end L4-e L5-m L6-k L7-n L8-a L9-c L10-h
L4-end L5-end L6-end L7-e L8-m L9-k L10-n
L7-end L8-end L9-end L10-e
L10-end`,
			"",
		},
		{
			"../audit/example02.txt",
			`20
##start
0 2 0
1 4 1
2 6 0
##end
3 5 3
0-1
0-3
1-2
3-2

L1-3 L2-1
L2-2 L3-3 L4-1
L2-3 L4-2 L5-3 L6-1
L4-3 L6-2 L7-3 L8-1
L6-3 L8-2 L9-3 L10-1
L8-3 L10-2 L11-3 L12-1
L10-3 L12-2 L13-3 L14-1
L12-3 L14-2 L15-3 L16-1
L14-3 L16-2 L17-3 L18-1
L16-3 L18-2 L19-3
L18-3 L20-3`,
			"",
		},
		{
			"../audit/example03.txt",
			`4
4 5 4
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
4-3

L1-1
L1-4 L2-1
L1-5 L2-4 L3-1
L2-5 L3-4 L4-1
L3-5 L4-4
L4-5`,
			"",
		},
		{
			"../audit/example04.txt",
			`9
##start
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
jimYoung-peter

L1-gilfoyle L3-dinish
L1-peter L2-gilfoyle L3-jimYoung L5-dinish
L2-peter L3-peter L4-gilfoyle L5-jimYoung L7-dinish
L4-peter L5-peter L6-gilfoyle L7-jimYoung L9-dinish
L6-peter L7-peter L8-gilfoyle L9-jimYoung
L8-peter L9-peter`,
			"",
		},
		{
			"../audit/example05.txt",
			`9
#rooms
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
I5-end

L1-A0 L4-B0 L6-C0
L1-A1 L2-A0 L4-B1 L5-B0 L6-C1
L1-A2 L2-A1 L3-A0 L4-E2 L5-B1 L6-C2 L9-B0
L1-end L2-A2 L3-A1 L4-D2 L5-E2 L6-C3 L7-A0 L9-B1
L2-end L3-A2 L4-D3 L5-D2 L6-I4 L7-A1 L8-A0 L9-E2
L3-end L4-end L5-D3 L6-I5 L7-A2 L8-A1 L9-D2
L5-end L6-end L7-end L8-A2 L9-D3
L8-end L9-end`,
			"",
		},
		/*{
			"../audit/example03.txt",
			``,
			"",
		},*/
		{
			"../audit/badexample00.txt",
			``,
			"The amount of ants must be a positive non-zero integer.",
		},
		{
			"../audit/badexample01.txt",
			``,
			"Links may not connect to the same room at both ends (3-3).",
		},
		{
			"../audit/badextra00.txt",
			``,
			"The first line must only contain the number of ants.",
		},
		{
			"../audit/badextra01.txt",
			``,
			"Expected number of ants followed by colony description.",
		},
		{
			"../audit/badextra02.txt",
			``,
			"No available path from the start to the end.",
		},
		{
			"nonexist.vnerjaiweviewn",
			``,
			"open nonexist.vnerjaiweviewn: no such file or directory",
		},
	}

	for _, test := range tests {
		res, e := runLemIn([]string{test.fname})
		if e != nil {
			if test.err == "" || test.err != e.Error() {
				t.Error("Mismatch error: expected \"" + test.err + "\", got \"" + e.Error())
			}
			continue
		} else if test.err != "" {
			t.Error("Expected error: \"" + test.err + "\", got nil")
			continue
		}
		fields := strings.SplitN(res, "\n\n", 2)
		if len(fields) != 2 {
			t.Error("Bad output, expected:\n" + test.res + "\ngot\n" + res)
			continue
		}
		efields := strings.SplitN(test.res, "\n\n", 2)
		if fields[0] != efields[0] {
			t.Error("Bad output, expected:\n" + test.res + "\ngot\n" + res)
			continue
		}
		e = verifyMoves(fields[1], efields[1])
		if e != nil {
			t.Error(e.Error())
			continue
		}
	}
}
