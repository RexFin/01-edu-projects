package parser

import (
	"reflect"
	"strings"
	"testing"

	"path-flow/internal/colony"
)

const validColony = `5
# ignored comment
##unknown command
##start
1 -2 0
2 1 1
##end
0 3 -4
1-2
2-0
`

func TestParse(t *testing.T) {
	start := &colony.Room{Name: "1", CordX: -2}
	middle := &colony.Room{Name: "2", CordX: 1, CordY: 1}
	end := &colony.Room{Name: "0", CordX: 3, CordY: -4}
	start.RelativeRooms = []*colony.Room{middle}
	middle.RelativeRooms = []*colony.Room{start, end}
	end.RelativeRooms = []*colony.Room{middle}
	want := colony.Colony{
		QuantityOfAnts: 5,
		StartRoom:      start,
		EndRoom:        end,
		ListOfMapRooms: map[string]*colony.Room{"1": start, "2": middle, "0": end},
		ListOfTunnels:  []colony.Tunnel{{From: "1", To: "2"}, {From: "2", To: "0"}},
	}
	tests := []struct {
		name  string
		input string
		want  *colony.Colony
	}{
		{"valid colony", validColony, &want},
		{"empty input", "", nil},
		{"invalid ant count", replace("5\n", "abc\n"), nil},
		{"zero ants", replace("5\n", "0\n"), nil},
		{"negative ants", replace("5\n", "-1\n"), nil},
		{"missing start", replace("##start\n", ""), nil},
		{"missing end", replace("##end\n", ""), nil},
		{"start marker without room", replace("1 -2 0\n", "##end\n1 -2 0\n"), nil},
		{"duplicate start", replace("1 -2 0\n", "1 -2 0\n##start\n"), nil},
		{"duplicate end", replace("0 3 -4\n", "0 3 -4\n##end\n3 0 0\n"), nil},
		{"duplicate room", replace("2 1 1\n", "1 1 1\n"), nil},
		{"invalid coordinates", replace("1 -2 0\n", "1 x 0\n"), nil},
		{"room starts with L", replace("1 -2 0\n", "Lroom -2 0\n"), nil},
		{"room contains #", replace("1 -2 0\n", "A#room -2 0\n"), nil},
		{"room contains hyphen", replace("1 -2 0\n", "A-room -2 0\n"), nil},
		{"unknown tunnel endpoint", replace("1-2\n", "1-X\n"), nil},
		{"duplicate tunnel", replace("1-2\n", "1-2\n2-1\n"), nil},
		{"self tunnel", replace("1-2\n", "1-1\n"), nil},
		{"malformed tunnel", replace("1-2\n", "1-2-0\n"), nil},
		{"room after tunnel", replace("1-2\n", "1-2\n3 0 0\n"), nil},
		{"start marker after tunnel", replace("1-2\n", "1-2\n##start\n3 0 0\n"), nil},
		{"start marker before ants", "##start\n" + validColony, nil},
		{"end marker before ants", "##end\n" + validColony, nil},
		{"start marker before ant count", "##start\n5\n1 -2 0\n##end\n0 3 -4\n1-0\n", nil},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := Parse(strings.NewReader(test.input))
			if test.want == nil {
				if err == nil {
					t.Fatal("Parse() succeeded, want an error")
				}
				return
			}
			if err != nil {
				t.Fatalf("Parse() returned unexpected error: %v", err)
			}
			if got.StartRoom != got.ListOfMapRooms["1"] || got.EndRoom != got.ListOfMapRooms["0"] {
				t.Fatal("endpoints must reference rooms in ListOfMapRooms")
			}
			if !reflect.DeepEqual(got, *test.want) {
				t.Errorf("Parse() = %#v, want %#v", got, *test.want)
			}
		})
	}
}

func replace(old, new string) string {
	return strings.Replace(validColony, old, new, 1)
}
