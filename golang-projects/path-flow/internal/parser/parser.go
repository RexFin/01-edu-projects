package parser

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"

	"path-flow/internal/colony"
)

func Parse(reader io.Reader) (colony.Colony, error) {
	farm := colony.Colony{ListOfMapRooms: make(map[string]*colony.Room)}
	scanner := bufio.NewScanner(reader)

	antsRead := false
	pending := ""
	tunnelsStarted := false
	seenStart := false
	seenEnd := false
	seenTunnels := make(map[colony.Tunnel]bool)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line == "" {
			continue
		}

		if line == "##start" || line == "##end" {
			if pending != "" {
				return farm, fmt.Errorf("invalid data format")
			}

			if tunnelsStarted {
				return farm, fmt.Errorf("invalid data format")
			}

			if line == "##start" {
				if seenStart {
					return farm, fmt.Errorf("invalid data format")
				}
				seenStart = true
				pending = "start"
			} else {
				if seenEnd {
					return farm, fmt.Errorf("invalid data format")
				}
				seenEnd = true
				pending = "end"
			}
			continue
		}

		if strings.HasPrefix(line, "#") {
			continue
		}

		if !antsRead {
			ants, err := strconv.Atoi(line)
			if err != nil || ants <= 0 {
				return farm, fmt.Errorf("invalid data format")
			}
			farm.QuantityOfAnts = ants
			antsRead = true
			continue
		}

		parts := strings.Fields(line)

		if len(parts) == 3 {
			if tunnelsStarted {
				return farm, fmt.Errorf("invalid data format")
			}

			name := parts[0]

			if strings.HasPrefix(name, "L") ||
				strings.Contains(name, "#") ||
				strings.Contains(name, "-") {
				return farm, fmt.Errorf("invalid data format")
			}

			if _, exists := farm.ListOfMapRooms[name]; exists {
				return farm, fmt.Errorf("invalid data format")
			}

			x, err1 := strconv.Atoi(parts[1])
			y, err2 := strconv.Atoi(parts[2])

			if err1 != nil || err2 != nil {
				return farm, fmt.Errorf("invalid data format")
			}

			room := &colony.Room{
				Name:  name,
				CordX: x,
				CordY: y,
			}

			farm.ListOfMapRooms[name] = room
			if pending == "start" {
				farm.StartRoom = room
				pending = ""
			} else if pending == "end" {
				farm.EndRoom = room
				pending = ""
			}

			continue
		}

		if len(parts) == 1 && strings.Contains(line, "-") {
			if pending != "" {
				return farm, fmt.Errorf("invalid data format")
			}

			tunnelsStarted = true
			names := strings.Split(line, "-")

			if len(names) != 2 ||
				names[0] == "" || names[1] == "" ||
				names[0] == names[1] {
				return farm, fmt.Errorf("invalid data format")
			}

			tunnel := colony.Tunnel{From: names[0], To: names[1]}
			reverse := colony.Tunnel{From: tunnel.To, To: tunnel.From}
			from, to := farm.ListOfMapRooms[tunnel.From], farm.ListOfMapRooms[tunnel.To]
			if from == nil || to == nil || seenTunnels[tunnel] || seenTunnels[reverse] {
				return farm, fmt.Errorf("invalid data format")
			}
			seenTunnels[tunnel] = true
			farm.ListOfTunnels = append(farm.ListOfTunnels, tunnel)
			from.RelativeRooms = append(from.RelativeRooms, to)
			to.RelativeRooms = append(to.RelativeRooms, from)
			continue
		}

		return farm, fmt.Errorf("invalid data format")
	}

	if err := scanner.Err(); err != nil {
		return farm, err
	}

	if !antsRead || pending != "" ||
		farm.StartRoom == nil || farm.EndRoom == nil ||
		len(farm.ListOfMapRooms) < 2 {
		return farm, fmt.Errorf("invalid data format")
	}

	return farm, nil
}
