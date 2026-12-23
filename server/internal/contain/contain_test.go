package contain

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/metrics"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/metrics/metricstest"
)

func explode() { panic("boom") }

// Off, which is the default, a panic is not touched: tests and the arena
// must still die of one.
func TestDoLeavesThePanicAloneWhenOff(t *testing.T) {
	defer func() {
		if got := recover(); got != "boom" {
			t.Fatalf("recovered %v, want the panic to reach the caller", got)
		}
	}()
	Do(nil, metrics.PanicLobby, explode)
	t.Fatal("Do returned")
}

func TestDoLogsTheStackAndCounts(t *testing.T) {
	undo := Enable()
	defer undo()
	var buf bytes.Buffer
	log := slog.New(slog.NewTextHandler(&buf, nil))
	labels := map[string]string{"where": metrics.PanicLobby}
	before := metricstest.Value(t, "cmdctrl_panics_recovered_total", labels)

	if !Do(log, metrics.PanicLobby, explode, "game_id", "g1") {
		t.Fatal("Do did not report the panic")
	}
	if Do(log, metrics.PanicLobby, func() {}) {
		t.Fatal("Do reported a panic that did not happen")
	}
	out := buf.String()
	for _, want := range []string{"level=ERROR", "boom", "game_id=g1", "contain.explode"} {
		if !strings.Contains(out, want) {
			t.Errorf("the log line lacks %q: %s", want, out)
		}
	}
	if got := metricstest.Value(t, "cmdctrl_panics_recovered_total", labels) - before; got != 1 {
		t.Errorf("counted %v panics, want 1", got)
	}
}

func TestEnableIsCounted(t *testing.T) {
	a, b := Enable(), Enable()
	a()
	a()
	if !Enabled() {
		t.Fatal("one test's undo turned off another's containment")
	}
	b()
	if Enabled() {
		t.Fatal("still on after every undo")
	}
}
