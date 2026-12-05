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
	TunnelCount    int
	ListOfMapRooms map[string]*Room
	StartRoom      *Room
	EndRoom        *Room
	StepsList      []string
}

type Ant struct {
	AntNumber   int
	CurrentRoom *Room
}
