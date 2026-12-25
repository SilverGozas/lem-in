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
	"math"
)

type residualNode struct {
	node      *node
	idx       int
	isFake    bool
	entrances []*residualLink
	exits     []*residualLink
	bestCost  int
	bestPrev  *residualNode
	bestLink  *residualLink
}

type residualLink struct {
	link     *link
	idx      int
	from, to *residualNode
	cost     int
}

type residualGraph struct {
	nodes      []*residualNode
	links      []*residualLink
	start, end *residualNode
}

func makeResidualGraph(c *colony, f *flow) (residualGraph, error) {
	g := residualGraph{
		make([]*residualNode, len(c.nodes)),
		[]*residualLink{},
		nil, nil,
	}

	for i, n := range c.nodes {
		g.nodes[i] = &residualNode{}
		g.nodes[i].node = n
		g.nodes[i].idx = i
		g.nodes[i].bestCost = math.MaxInt
		if n == c.start {
			g.nodes[i].bestCost = 0
			g.start = g.nodes[i]
		}
		if n == c.end {
			g.end = g.nodes[i]
		}
	}

	isUsedNodes := make([]bool, len(c.nodes))
	isUsedLinks := make([]bool, len(c.links))
	goesBackLinks := make([]bool, len(c.links))
	fakeNodes := make([]*residualNode, len(c.nodes))

	for _, p := range f.paths {
		prev := c.start
		for _, l := range p.links {
			if l.nodes[1] == prev {
				goesBackLinks[l.idx] = true
				prev = l.nodes[0]
			} else {
				prev = l.nodes[1]
			}
			isUsedLinks[l.idx] = true
			for _, n := range l.nodes {
				isUsedNodes[n.idx] = true
				if n == c.start || n == c.end || fakeNodes[n.idx] != nil {
					fakeNodes[n.idx] = &residualNode{}
					fakeNodes[n.idx].node = n
					fakeNodes[n.idx].idx = len(g.nodes)
					fakeNodes[n.idx].isFake = true
					fakeNodes[n.idx].bestCost = math.MaxInt
					g.nodes = append(g.nodes, fakeNodes[n.idx])
				}
			}
		}
	}

	for _, l := range c.links {
		if isUsedLinks[l.idx] {
			if goesBackLinks[l.idx] {
				g.links = append(g.links, &residualLink{l, len(g.links), g.nodes[l.nodes[0].idx], g.nodes[l.nodes[1].idx], -1})
				g.links = append(g.links, &residualLink{l, len(g.links), fakeNodes[l.nodes[0].idx], g.nodes[l.nodes[1].idx], -1})
			} else {
				g.links = append(g.links, &residualLink{l, len(g.links), g.nodes[l.nodes[1].idx], g.nodes[l.nodes[0].idx], -1})
				g.links = append(g.links, &residualLink{l, len(g.links), fakeNodes[l.nodes[1].idx], g.nodes[l.nodes[0].idx], -1})
			}
			continue
		}
		if isUsedNodes[l.nodes[0].idx] && isUsedNodes[l.nodes[1].idx] {
			g.links = append(g.links, &residualLink{l, len(g.links), g.nodes[l.nodes[0].idx], fakeNodes[l.nodes[1].idx], 1})
			g.links = append(g.links, &residualLink{l, len(g.links), g.nodes[l.nodes[1].idx], fakeNodes[l.nodes[0].idx], 1})
			continue
		}
		if isUsedNodes[l.nodes[0].idx] {
			g.links = append(g.links, &residualLink{l, len(g.links), g.nodes[l.nodes[0].idx], g.nodes[l.nodes[1].idx], 1})
			g.links = append(g.links, &residualLink{l, len(g.links), g.nodes[l.nodes[1].idx], fakeNodes[l.nodes[0].idx], 1})
			continue
		}
		if isUsedNodes[l.nodes[1].idx] {
			g.links = append(g.links, &residualLink{l, len(g.links), g.nodes[l.nodes[0].idx], fakeNodes[l.nodes[1].idx], 1})
			g.links = append(g.links, &residualLink{l, len(g.links), g.nodes[l.nodes[1].idx], g.nodes[l.nodes[0].idx], 1})
			continue
		}
		g.links = append(g.links, &residualLink{l, len(g.links), g.nodes[l.nodes[0].idx], g.nodes[l.nodes[1].idx], 1})
		g.links = append(g.links, &residualLink{l, len(g.links), g.nodes[l.nodes[1].idx], g.nodes[l.nodes[0].idx], 1})
	}

	for _, l := range g.links {
		l.from.exits = append(l.from.exits, l)
		l.to.entrances = append(l.from.entrances, l)
	}

	return g, nil
}
