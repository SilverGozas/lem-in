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

type residualNode struct {
	node      *node
	entrances []*residualLink
	exits     []*residualLink
	bestCost  int
	bestPrev  *residualNode
	bestLink  *residualLink
}

type residualLink struct {
	link     *link
	from, to *residualNode
	cost     int
}

type residualGraph struct {
	nodes      []residualNode
	links      []residualLink
	start, end *residualNode
}

func makeResidualGraph(c *colony, p []path) (residualGraph, error) {
	return residualGraph{}, nil
}
