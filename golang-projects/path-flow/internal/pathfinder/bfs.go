package pathfinder

import (
	"slices"

	"path-flow/internal/colony"
)

func ShortestPath(farm colony.Colony) ([]string, bool) {
	start, end := farm.StartRoom, farm.EndRoom
	if start == nil || end == nil || farm.ListOfMapRooms[start.Name] != start || farm.ListOfMapRooms[end.Name] != end {
		return nil, false
	}

	queue := []*colony.Room{start}
	previous := map[*colony.Room]*colony.Room{start: nil}
	for head := 0; head < len(queue); head++ {
		current := queue[head]
		if current == end {
			var path []string
			for room := end; room != nil; room = previous[room] {
				path = append(path, room.Name)
			}
			slices.Reverse(path)
			return path, true
		}
		for _, next := range current.RelativeRooms {
			if next == nil || farm.ListOfMapRooms[next.Name] != next {
				continue
			}
			if _, visited := previous[next]; visited {
				continue
			}
			previous[next] = current
			queue = append(queue, next)
		}
	}
	return nil, false
}
