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
	"strings"
	"strconv"
)

type node struct {
	name  string
	idx   int
	x, y  int
	links []*link
}

type link struct {
	nodes [2]*node
	idx   int
}

type colony struct {
	nodes      []*node
	nodeMap    map[string]*node
	links      []*link
	start, end *node
}

func parseNode(line string) (node, bool) {
	fields := strings.Fields(line)
	if len(fields) != 3 {
		return node{}, false
	}
	x, ex := strconv.Atoi(fields[1])
	y, ey := strconv.Atoi(fields[2])
	if ex != nil || ey != nil {
		return node{}, false
	}
	return node{fields[0], 0, x, y, []*link{}}, true
}

func parseColony(desc string) (colony, error) {
	c := colony{}
	c.nodeMap = make(map[string]*node)

	var isStart, isEnd, isLink bool
	for _, line := range strings.Split(desc, "\n") {
		if []rune(line)[0] == '#' && line != "##start" && line != "##end" {
			// Found comment line, skip
			continue
		}
		if !isLink {
			if !isStart && !isEnd {
				if line == "##start" {
					if c.start != nil {
						return colony{}, fmt.Errorf("There should only be one ##start.")
					}
					isStart = true
					continue
				}
				if line == "##end" {
					if c.end != nil {
						return colony{}, fmt.Errorf("There should only be one ##end.")
					}
					isEnd = true
					continue
				}
			}
			n, isNode := parseNode(line)
			if isNode {
				n.idx = len(c.nodes)
				_, e := c.nodeMap[n.name]
				if e {
					return colony{}, fmt.Errorf("Two nodes can't have the same name.")
				}
				c.nodeMap[n.name] = &n
				c.nodes = append(c.nodes, &n)
				if isStart {
					c.start = &n
					isStart = false
				}
				if isEnd {
					c.end = &n
					isEnd = false
				}
				continue
			}
			if isStart {
				return colony{}, fmt.Errorf("The ##start line must be followed by a node.")
			}
			if isEnd {
				return colony{}, fmt.Errorf("The ##end line must be followed by a node.")
			}
			isLink = true
		}
		if line == "##start" {
			return colony{}, fmt.Errorf("The ##start line must be in a node list.")
		}
		if line == "##end" {
			return colony{}, fmt.Errorf("The ##end line must be in a node list.")
		}

		fields := strings.Split(line, "-")
		if len(fields) != 2 {
			return colony{}, fmt.Errorf(`A link should be two node names separated by a "-".`)
		}
		start, es := c.nodeMap[fields[0]]
		end, ee := c.nodeMap[fields[1]]
		if !es {
			return colony{}, fmt.Errorf("%s", `Invalid link "` + line + `" (no such room: "` + fields[0] + `").`)
		}
		if !ee {
			return colony{}, fmt.Errorf("%s", `Invalid link "` + line + `" (no such room: "` + fields[1] + `").`)
		}
		l := &link{[2]*node{start, end}, len(c.links)}
		c.links = append(c.links, l)
		start.links = append(start.links, l)
		end.links = append(end.links, l)
	}
	if c.start == nil {
		return colony{}, fmt.Errorf("No start room found.")
	}
	if c.end == nil {
		return colony{}, fmt.Errorf("No end room found.")
	}
	return c, nil
}
