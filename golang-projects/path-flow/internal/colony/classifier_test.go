package colony

import (
	"io"
	"os"
	"testing"
)

type topologyCase struct {
	name      string
	rooms     int
	tunnels   int
	wantRatio float64
	wantLabel string
	expectErr bool
}

var topologyCases = []topologyCase{
	{
		name:      "Dense example from task",
		rooms:     6,
		tunnels:   13,
		wantRatio: 13.0 / 6.0,
		wantLabel: "dense",
	},
	{
		name:      "Sparse basic",
		rooms:     10,
		tunnels:   9,
		wantRatio: 0.9,
		wantLabel: "sparse",
	},
	{
		name:      "Sparse just below 1.2",
		rooms:     100,
		tunnels:   119,
		wantRatio: 1.19,
		wantLabel: "sparse",
	},
	{
		name:      "Connected exact lower bound 1.2",
		rooms:     5,
		tunnels:   6,
		wantRatio: 1.2,
		wantLabel: "connected",
	},
	{
		name:      "Connected middle",
		rooms:     4,
		tunnels:   6,
		wantRatio: 1.5,
		wantLabel: "connected",
	},
	{
		name:      "Connected exact upper bound 2.0",
		rooms:     5,
		tunnels:   10,
		wantRatio: 2.0,
		wantLabel: "connected",
	},
	{
		name:      "Dense just above 2.0",
		rooms:     100,
		tunnels:   201,
		wantRatio: 2.01,
		wantLabel: "dense",
	},
	{
		name:      "Zero tunnels is valid",
		rooms:     5,
		tunnels:   0,
		wantRatio: 0.0,
		wantLabel: "sparse",
	},
	{
		name:      "Zero rooms",
		rooms:     0,
		tunnels:   5,
		expectErr: true,
	},
	{
		name:      "Negative rooms",
		rooms:     -3,
		tunnels:   5,
		expectErr: true,
	},
	{
		name:      "Negative tunnels",
		rooms:     5,
		tunnels:   -1,
		expectErr: true,
	},
}

type loadCase struct {
	name      string
	ants      int
	rooms     int
	wantRatio float64
	wantLabel string
	expectErr bool
}

var loadCases = []loadCase{
	{
		name:      "Light basic",
		ants:      4,
		rooms:     5,
		wantRatio: 0.8,
		wantLabel: "light",
	},
	{
		name:      "Light just below 1.0",
		ants:      99,
		rooms:     100,
		wantRatio: 0.99,
		wantLabel: "light",
	},
	{
		name:      "Moderate exact lower bound 1.0",
		ants:      5,
		rooms:     5,
		wantRatio: 1.0,
		wantLabel: "moderate",
	},
	{
		name:      "Moderate example from task",
		ants:      9,
		rooms:     6,
		wantRatio: 1.5,
		wantLabel: "moderate",
	},
	{
		name:      "Moderate exact upper bound 3.0",
		ants:      15,
		rooms:     5,
		wantRatio: 3.0,
		wantLabel: "moderate",
	},
	{
		name:      "Heavy above 3.0",
		ants:      16,
		rooms:     5,
		wantRatio: 3.2,
		wantLabel: "heavy",
	},
	{
		name:      "Zero ants is valid",
		ants:      0,
		rooms:     5,
		wantRatio: 0.0,
		wantLabel: "light",
	},
	{
		name:      "Zero rooms",
		ants:      5,
		rooms:     0,
		expectErr: true,
	},
	{
		name:      "Zero ants and negative rooms",
		ants:      0,
		rooms:     -1,
		expectErr: true,
	},
	{
		name:      "Negative ants",
		ants:      -2,
		rooms:     5,
		expectErr: true,
	},
}

func assertError(t *testing.T, err error, expectErr bool) {
	t.Helper()
	if expectErr && err == nil {
		t.Fatal("expected error, got nil")
	}
	if !expectErr && err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestConnectivityRatio(t *testing.T) {
	for _, tt := range topologyCases {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ConnectivityRatio(tt.rooms, tt.tunnels)
			assertError(t, err, tt.expectErr)
			if tt.expectErr {
				return
			}
			if got != tt.wantRatio {
				t.Fatalf("want ratio: %v, got: %v", tt.wantRatio, got)
			}
		})
	}
}

func TestConnectivityLabel(t *testing.T) {
	for _, tt := range topologyCases {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ConnectivityLabel(tt.rooms, tt.tunnels)
			assertError(t, err, tt.expectErr)
			if tt.expectErr {
				return
			}
			if got != tt.wantLabel {
				t.Fatalf("want label: %q, got: %q", tt.wantLabel, got)
			}
		})
	}
}

func TestAntLoadRatio(t *testing.T) {
	for _, tt := range loadCases {
		t.Run(tt.name, func(t *testing.T) {
			got, err := AntLoadRatio(tt.ants, tt.rooms)
			assertError(t, err, tt.expectErr)
			if tt.expectErr {
				return
			}
			if got != tt.wantRatio {
				t.Fatalf("want ratio: %v, got: %v", tt.wantRatio, got)
			}
		})
	}
}

func TestAntLoadLabel(t *testing.T) {
	for _, tt := range loadCases {
		t.Run(tt.name, func(t *testing.T) {
			got, err := AntLoadLabel(tt.ants, tt.rooms)
			assertError(t, err, tt.expectErr)
			if tt.expectErr {
				return
			}
			if got != tt.wantLabel {
				t.Fatalf("want label: %q, got: %q", tt.wantLabel, got)
			}
		})
	}
}

func TestPrintProfile(t *testing.T) {
	t.Run("Valid example", func(t *testing.T) {
		oldStdout := os.Stdout
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatalf("failed to create pipe: %v", err)
		}
		os.Stdout = w
		defer func() {
			os.Stdout = oldStdout
			_ = r.Close()
		}()

		callErr := PrintProfile(9, 6, 13)
		_ = w.Close()
		os.Stdout = oldStdout

		assertError(t, callErr, false)

		outBytes, err := io.ReadAll(r)
		if err != nil {
			t.Fatalf("failed to read captured stdout: %v", err)
		}

		want := "# Colony profile: rooms 6 | tunnels 13 | topology: dense\n" +
			"# Ant load: 9 ants | rooms 6 | load: moderate\n"
		if got := string(outBytes); got != want {
			t.Fatalf("\nwant:\n%q\ngot:\n%q", want, got)
		}
	})

	t.Run("Invalid rooms", func(t *testing.T) {
		assertError(t, PrintProfile(5, 0, 10), true)
	})

	t.Run("Invalid negative tunnels", func(t *testing.T) {
		assertError(t, PrintProfile(5, 5, -1), true)
	})

	t.Run("Invalid negative ants", func(t *testing.T) {
		assertError(t, PrintProfile(-1, 5, 10), true)
	})
}
