package colony

import (
	"errors"
	"fmt"
)

func ConnectivityRatio(numberOfRooms, numberOfTunnels int) (string, error) {
	if numberOfRooms <= 0 || numberOfTunnels <= 0 {
		return "", errors.New("ERROR: divided to zero")
	}

	connectivity_ratio := float64(numberOfTunnels) / float64(numberOfRooms)
	var topology string

	if connectivity_ratio < 1.2 {
		topology = "sparse"
	} else if connectivity_ratio <= 2.0 {
		topology = "connected"
	} else {
		topology = "dense"
	}

	fmt.Printf("# Colony profile: rooms %d | tunnels %d | topology: %s\n", numberOfRooms, numberOfTunnels, topology)

	return topology, nil
}

func AntLoadRatio(numberOfAnts, numberOfRooms int) (string, error) {
	if numberOfRooms <= 0 || numberOfAnts <= 0 {
		return "", errors.New("ERROR: divided to zero")
	}

	classify_ratio := float64(numberOfAnts) / float64(numberOfRooms)
	var load string

	if classify_ratio < 1 {
		load = "light"
	} else if classify_ratio <= 3 {
		load = "moderate"
	} else {
		load = "heavy"
	}

	fmt.Printf("# Ant load: %d ants | rooms %d | load: %s\n", numberOfAnts, numberOfRooms, load)

	return load, nil
}
