package autoprocs

import (
	"bytes"
	"io"
	"runtime"
	"strings"
	"testing"
)

func TestAutoSetSetsGOMAXPROCSAndUsesWriter(t *testing.T) {
	t.Setenv(_EnvNameGoMaxProcs, "")
	previous := runtime.GOMAXPROCS(-1)
	t.Cleanup(func() { runtime.GOMAXPROCS(previous) })
	runtime.GOMAXPROCS(1)

	var output bytes.Buffer
	AutoSet(&output)

	if got, want := runtime.GOMAXPROCS(-1), runtime.NumCPU(); got != want {
		t.Fatalf("GOMAXPROCS = %d, want NumCPU() = %d", got, want)
	}
	if got := output.String(); !strings.Contains(got, "automaxprocs current GOMAXPROCS=") {
		t.Fatalf("AutoSet log = %q, want current GOMAXPROCS entry", got)
	}
}

func TestAutoSetRespectsEnvironmentOverride(t *testing.T) {
	previous := runtime.GOMAXPROCS(-1)
	t.Cleanup(func() { runtime.GOMAXPROCS(previous) })
	runtime.GOMAXPROCS(1)
	t.Setenv(_EnvNameGoMaxProcs, "2")

	AutoSet(io.Discard)
	if got := runtime.GOMAXPROCS(-1); got != 1 {
		t.Fatalf("GOMAXPROCS = %d, want unchanged value 1", got)
	}
}
