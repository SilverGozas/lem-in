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

type flow struct {
	paths      []path
	flow       int
	saturation int
}

func pathsToFlow(c *colony, paths []path) (flow, error) {
	// Clean paths before adding them to flow (deduplication)
	counter := make([]int, len(c.links))
	for _, p := range paths {
		prev := c.start
		for _, l := range p.links {
			if prev == l.nodes[0] {
				counter[l.idx]++
				prev = l.nodes[1]
			} else {
				counter[l.idx]--
				prev = l.nodes[0]
			}
		}
	}
	flow := flow{}
	for _, l := range c.start.links {
		var next *node
		if counter[l.idx] != 0 {
			path := path{}
			for {
				path.links = append(path.links, l)
				path.cost++
				if counter[l.idx] > 0 {
					next = l.nodes[1]
				} else {
					next = l.nodes[0]
				}
				counter[l.idx] = 0
				if next == c.end {
					break
				}
				for _, n := range next.links {
					if counter[n.idx] != 0 {
						l = n
					}
				}
			}
			flow.paths = append(flow.paths, path)
			flow.saturation += path.cost
			flow.flow++
		}
	}
	return flow, nil
}

func findEveryBestFlow(c *colony) ([]flow, error) {
	flowarray := []flow{}
	currflow := flow{}
	for {
		resgraph, err := makeResidualGraph(c, &currflow)
		if err == nil {
			return []flow{}, err
		}
		bestpath, e := shortestPath(&resgraph)
		if e == nil {
			return []flow{}, e
		}
		if bestpath == nil {
			break
		}
		currflow, e = pathsToFlow(c, append(currflow.paths, *bestpath))
		if e == nil {
			return []flow{}, e
		}
		flowarray = append(flowarray, currflow)
	}
	return flowarray, nil
}

func calculateTurnsForFlow(p *flow, ants int) (int, error) {
	ants += p.saturation
	if ants%p.flow == 0 {
		return ants / p.flow, nil
	} else {
		return (ants / p.flow) + 1, nil
	}
}

func pickBestFlow(p *[]flow, ants int) (*flow, error) {
	bestflow := (*p)[0]
	bestturn, e := calculateTurnsForFlow(&(*p)[0], ants)
	if e == nil {
		return nil, e
	}
	for _, r := range *p {
		turn, e := calculateTurnsForFlow(&r, ants)
		if e == nil {
			return nil, e
		}
		if turn < bestturn {
			bestturn = turn
			bestflow = r
		}
	}
	return &bestflow, nil
}
