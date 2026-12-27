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

import "fmt"

type move struct {
	ant     int
	turn    int
	link    *link
	forward bool
}

type allMoves [][]move

func generateTurns(c *colony, f *flow, ants int) (allMoves, error) {
	if f.flow == 0 {
		return allMoves{}, fmt.Errorf("No available path from the start to the end.")
	}
	if ants <= 0 {
		return allMoves{}, fmt.Errorf("The amount of ants must be a positive integer.")
	}
	turns := allMoves{}
	ant := 0
turns:
	for turn := 0; ; turn++ {
		turns = append(turns, []move{})
		for _, p := range f.paths {
			pTurn := turn - p.cost
			if pTurn+1 < 0 {
				continue
			}
			lastNeg := false
			last := c.start
			for i, l := range p.links {
				forward := false
				if l.nodes[0] == last {
					forward = true
					last = l.nodes[1]
				} else {
					last = l.nodes[0]
				}
				if (lastNeg && p.costs[i] < 0) || (!lastNeg && p.costs[i] > 0) {
					pTurn += p.costs[i]
				}
				turns[pTurn] = append(turns[pTurn], move{ant, pTurn, l, forward})
				lastNeg = p.costs[i] < 0
			}
			ant++
			if ant >= ants {
				break turns
			}
		}
	}

	for ti, t := range turns {
		for mi, m := range t {
			for pi, pm := range t[:mi] {
				if m.link == pm.link && m.forward != pm.forward {
					turns[ti][mi].link = nil
					turns[ti][pi].link = nil
					break
				}
			}
		}
	}

	for turn := len(turns) - 1; turn > 0; turn-- {
	moves:
		for _, m := range turns[turn] {
			if m.link == nil {
				continue
			}
			mStart := m.link.nodes[1]
			if m.forward {
				mStart = m.link.nodes[0]
			}
			if mStart == c.start {
				continue
			}
			for pi, pm := range turns[turn-1] {
				if pm.link == nil {
					continue
				}
				pmEnd := pm.link.nodes[0]
				if pm.forward {
					pmEnd = pm.link.nodes[1]
				}
				if mStart == pmEnd {
					turns[turn-1][pi].ant = m.ant
					continue moves
				}
			}
			return allMoves{}, fmt.Errorf("Lost ant at movement cleanup")
		}
	}

	return turns, nil
}

func formatTurns(turns *allMoves) (string, error) {
	res := ""
	for _, t := range *turns {
		tString := ""
		for _, m := range t {
			if m.link == nil {
				continue
			}
			if tString != "" {
				tString += " "
			}
			if m.forward {
				tString += fmt.Sprintf("L%d-%s", m.ant+1, m.link.nodes[1].name)
			} else {
				tString += fmt.Sprintf("L%d-%s", m.ant+1, m.link.nodes[0].name)
			}
		}
		if res != "" {
			res += "\n"
		}
		res += tString
	}
	return res, nil
}
