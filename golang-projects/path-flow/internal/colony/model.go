package colony

type Room struct {
	Name             string
	CordX            int
	CordY            int
	RelativeRooms    []*Room
	CurrentAntInRoom *Ant
}

type Colony struct {
	QuantityOfAnts int
	ListOfMapRooms map[string]*Room
	ListOfTunnels  []Tunnel
	StartRoom      *Room
	EndRoom        *Room
	StepsList      []string
}

type Ant struct {
	AntNumber   int
	CurrentRoom *Room
}

type Tunnel struct {
	From string
	To   string
}
