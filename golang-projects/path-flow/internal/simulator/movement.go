package simulator

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"path-flow/internal/colony"
)

var (
	ErrNoPaths      = errors.New("no paths provided")
	ErrInvalidPaths = errors.New("invalid paths")
)

type activeAnt struct {
	number int
	path   []string
	step   int
}

type move struct {
	antNumber int
	room      string
}

// Run распределяет муравьёв по вершинно-непересекающимся путям и возвращает
// список строк с ходами (по одной строке на ход в формате "Lx-y ...").
func Run(ants []colony.Ant, paths [][]string) ([]string, error) {
	if len(ants) == 0 {
		return nil, nil
	}

	validPaths, alreadyAtEnd, err := preparePaths(paths)
	if err != nil {
		return nil, err
	}
	if alreadyAtEnd {
		return nil, nil
	}

	remaining := distributeAnts(validPaths, len(ants))
	nextAnt := 0
	var active []activeAnt
	var turns []string

	for nextAnt < len(ants) || len(active) > 0 {
		var moves []move
		nextActive := make([]activeAnt, 0, len(active)+len(validPaths))

		for _, a := range active {
			a.step++
			room := a.path[a.step]
			moves = append(moves, move{antNumber: a.number, room: room})
			if a.step < len(a.path)-1 {
				nextActive = append(nextActive, a)
			}
		}

		for p, path := range validPaths {
			if remaining[p] == 0 {
				continue
			}
			remaining[p]--
			antNum := ants[nextAnt].AntNumber
			nextAnt++

			room := path[1]
			moves = append(moves, move{antNumber: antNum, room: room})
			if len(path) > 2 {
				nextActive = append(nextActive, activeAnt{
					number: antNum,
					path:   path,
					step:   1,
				})
			}
		}

		active = nextActive
		if len(moves) > 0 {
			turns = append(turns, formatTurn(moves))
		}
	}

	return turns, nil
}

func preparePaths(paths [][]string) ([][]string, bool, error) {
	if len(paths) == 0 {
		return nil, false, ErrNoPaths
	}

	for _, p := range paths {
		if len(p) == 0 {
			return nil, false, ErrInvalidPaths
		}
		if len(p) == 1 {
			if p[0] == "" {
				return nil, false, ErrInvalidPaths
			}
			return nil, true, nil
		}
	}

	start := paths[0][0]
	end := paths[0][len(paths[0])-1]
	if start == "" || end == "" || start == end {
		return nil, false, ErrInvalidPaths
	}

	sorted := make([][]string, len(paths))
	usedIntermediate := make(map[string]bool)
	directUsed := false

	for i, p := range paths {
		if p[0] != start || p[len(p)-1] != end {
			return nil, false, ErrInvalidPaths
		}
		if len(p) == 2 {
			if directUsed {
				return nil, false, ErrInvalidPaths
			}
			directUsed = true
		}
		for j := 1; j < len(p)-1; j++ {
			room := p[j]
			if room == "" || room == start || room == end || usedIntermediate[room] {
				return nil, false, ErrInvalidPaths
			}
			usedIntermediate[room] = true
		}
		sorted[i] = slices.Clone(p)
	}

	slices.SortFunc(sorted, func(a, b []string) int {
		if len(a) != len(b) {
			return len(a) - len(b)
		}
		return slices.Compare(a, b)
	})

	return sorted, false, nil
}

func distributeAnts(paths [][]string, antCount int) []int {
	counts := make([]int, len(paths))

	for range antCount {
		bestIdx := 0
		bestFinish := len(paths[0]) - 1 + counts[0]
		for i := 1; i < len(paths); i++ {
			finish := len(paths[i]) - 1 + counts[i]
			if finish < bestFinish {
				bestFinish = finish
				bestIdx = i
			}
		}
		counts[bestIdx]++
	}

	return counts
}

func formatTurn(moves []move) string {
	slices.SortFunc(moves, func(a, b move) int {
		return a.antNumber - b.antNumber
	})

	parts := make([]string, len(moves))
	for i, m := range moves {
		parts[i] = fmt.Sprintf("L%d-%s", m.antNumber, m.room)
	}
	return strings.Join(parts, " ")
}
