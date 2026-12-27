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
)

type path struct {
	links []*link
	costs []int
	cost  int
}

func shortestPath(g *residualGraph) (*path, error) {
	state := make([]struct {
		cost       int
		link       *residualLink
		lastChange int
	}, len(g.nodes))

	queue := make(chan *residualNode, len(g.links)*2+1)
	queue <- g.start

	for iter := 1; iter <= len(g.links)+1; iter++ {
		queue <- nil
		node := <-queue
		if node == nil {
			break
		}
		for ; node != nil; node = <-queue {
			if state[node.idx].lastChange == iter {
				continue
			}
			state[node.idx].lastChange = iter
			for _, l := range node.exits {
				if state[l.to.idx].cost > state[node.idx].cost+l.cost || state[l.to.idx].link == nil {
					state[l.to.idx].cost = state[node.idx].cost + l.cost
					state[l.to.idx].link = l
					queue <- l.to
				}
			}
		}
	}
	queue <- nil
	node := <-queue
	if node != nil {
		return nil, fmt.Errorf("Negative cycle detected.")
	}

	if state[g.end.idx].link == nil {
		// No path to the end
		return nil, nil
	}

	residualPath := []*residualLink{}
	var link *residualLink
	for prev := g.end; prev != g.start; prev = link.from {
		link = state[prev.idx].link
		residualPath = append(residualPath, link)
	}

	path := path{}
	for idx := len(residualPath) - 1; idx >= 0; idx-- {
		path.links = append(path.links, residualPath[idx].link)
		path.costs = append(path.costs, residualPath[idx].cost)
		path.cost += residualPath[idx].cost
	}

	return &path, nil
}
