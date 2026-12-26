package simulator

import "path-flow/internal/colony"

func CreateAnts(count int, start *colony.Room) []colony.Ant {
	ants := make([]colony.Ant, count)

	for i := range ants {
		ants[i] = colony.Ant{
			AntNumber:   i + 1,
			CurrentRoom: start,
		}
	}

	return ants
}

func MoveAnt(ant *colony.Ant, room *colony.Room) {
	ant.CurrentRoom = room
}
