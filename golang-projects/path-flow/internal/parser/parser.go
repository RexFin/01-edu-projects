package parser

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type Room struct {
	Name string
	X    int
	Y    int
}

type Tunnel struct {
	From string
	To   string
}

type Colony struct {
	Ants    int
	Rooms   map[string]Room
	Tunnels []Tunnel
	Start   string
	End     string
}

func Parse(reader io.Reader) (Colony, error) {
	colony := Colony{
		Rooms: make(map[string]Room),
	}

	scanner := bufio.NewScanner(reader)

	antsRead := false
	pending := ""
	tunnelsStarted := false
	seenStart := false
	seenEnd := false
	tunnelNames := make(map[string]bool)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line == "" {
			continue
		}

		if line == "##start" || line == "##end" {
			if pending != "" {
				return colony, fmt.Errorf("invalid data format")
			}

			if tunnelsStarted {
				return colony, fmt.Errorf("invalid data format")
			}

			if line == "##start" {
				if seenStart {
					return colony, fmt.Errorf("invalid data format")
				}
				seenStart = true
				pending = "start"
			} else {
				if seenEnd {
					return colony, fmt.Errorf("invalid data format")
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
				return colony, fmt.Errorf("invalid data format")
			}
			colony.Ants = ants
			antsRead = true
			continue
		}

		parts := strings.Fields(line)

		if len(parts) == 3 {
			if tunnelsStarted {
				return colony, fmt.Errorf("invalid data format")
			}

			name := parts[0]

			if strings.HasPrefix(name, "L") ||
				strings.Contains(name, "#") ||
				strings.Contains(name, "-") {
				return colony, fmt.Errorf("invalid data format")
			}

			if _, exists := colony.Rooms[name]; exists {
				return colony, fmt.Errorf("invalid data format")
			}

			x, err1 := strconv.Atoi(parts[1])
			y, err2 := strconv.Atoi(parts[2])

			if err1 != nil || err2 != nil {
				return colony, fmt.Errorf("invalid data format")
			}

			colony.Rooms[name] = Room{
				Name: name,
				X:    x,
				Y:    y,
			}

			if pending == "start" {
				colony.Start = name
				pending = ""
			} else if pending == "end" {
				colony.End = name
				pending = ""
			}

			continue
		}

		if len(parts) == 1 && strings.Contains(line, "-") {
			if pending != "" {
				return colony, fmt.Errorf("invalid data format")
			}

			tunnelsStarted = true
			names := strings.Split(line, "-")

			if len(names) != 2 ||
				names[0] == "" || names[1] == "" ||
				names[0] == names[1] {
				return colony, fmt.Errorf("invalid data format")
			}

			key := names[0] + "-" + names[1]
			reverseKey := names[1] + "-" + names[0]

			if tunnelNames[key] || tunnelNames[reverseKey] {
				return colony, fmt.Errorf("invalid data format")
			}

			tunnelNames[key] = true

			colony.Tunnels = append(colony.Tunnels, Tunnel{
				From: names[0],
				To:   names[1],
			})

			continue
		}

		return colony, fmt.Errorf("invalid data format")
	}

	if err := scanner.Err(); err != nil {
		return colony, err
	}

	if !antsRead || pending != "" ||
		colony.Start == "" || colony.End == "" ||
		len(colony.Rooms) < 2 {
		return colony, fmt.Errorf("invalid data format")
	}

	for _, tunnel := range colony.Tunnels {
		if _, ok := colony.Rooms[tunnel.From]; !ok {
			return colony, fmt.Errorf("invalid data format")
		}
		if _, ok := colony.Rooms[tunnel.To]; !ok {
			return colony, fmt.Errorf("invalid data format")
		}
	}

	return colony, nil
}
