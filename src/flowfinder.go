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

func pathsToFlow([]path) (flow, error) {
	// Clean paths before adding them to flow (deduplication)
	return flow{}, nil
}

func findEveryBestFlow(c *colony) ([]flow, error) {
	return []flow{}, nil
}

func calculateTurnsForFlow(p *flow, ants int) (int, error) {
	return 0, nil
}

func pickBestFlow(p *[]flow, ants int) (*flow, error) {
	return nil, nil
}
