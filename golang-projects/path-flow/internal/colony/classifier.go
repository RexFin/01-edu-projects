package colony

import (
	"errors"
	"fmt"
)

func ConnectivityRatio(numberOfRooms, numberOfTunnels int) (float64, error) {
	if numberOfRooms <= 0 {
		return 0, errors.New("number of rooms must be greater than zero")
	}
	if numberOfTunnels < 0 {
		return 0, errors.New("number of tunnels cannot be negative")
	}

	return float64(numberOfTunnels) / float64(numberOfRooms), nil
}

func ConnectivityLabel(numberOfRooms, numberOfTunnels int) (string, error) {
	ratio, err := ConnectivityRatio(numberOfRooms, numberOfTunnels)
	if err != nil {
		return "", err
	}

	switch {
	case ratio < 1.2:
		return "sparse", nil
	case ratio <= 2.0:
		return "connected", nil
	default:
		return "dense", nil
	}
}

func AntLoadRatio(numberOfAnts, numberOfRooms int) (float64, error) {
	if numberOfRooms <= 0 {
		return 0, errors.New("number of rooms must be greater than zero")
	}
	if numberOfAnts < 0 {
		return 0, errors.New("number of ants cannot be negative")
	}

	return float64(numberOfAnts) / float64(numberOfRooms), nil
}

func AntLoadLabel(numberOfAnts, numberOfRooms int) (string, error) {
	ratio, err := AntLoadRatio(numberOfAnts, numberOfRooms)
	if err != nil {
		return "", err
	}

	switch {
	case ratio < 1.0:
		return "light", nil
	case ratio <= 3.0:
		return "moderate", nil
	default:
		return "heavy", nil
	}
}

func PrintProfile(numberOfAnts, numberOfRooms, numberOfTunnels int) error {
	topology, err := ConnectivityLabel(numberOfRooms, numberOfTunnels)
	if err != nil {
		return err
	}

	load, err := AntLoadLabel(numberOfAnts, numberOfRooms)
	if err != nil {
		return err
	}

	fmt.Printf("# Colony profile: rooms %d | tunnels %d | topology: %s\n", numberOfRooms, numberOfTunnels, topology)
	fmt.Printf("# Ant load: %d ants | rooms %d | load: %s\n", numberOfAnts, numberOfRooms, load)

	return nil
}
