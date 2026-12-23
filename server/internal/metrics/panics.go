package metrics

import "github.com/prometheus/client_golang/prometheus"

// panics.go counts what ADR 0244 (#7507) contains: a panic the server
// recovered instead of dying of, the tables closed for one, and the
// tables a boot leaves on disk because they were busy in recent crashes.

// Values of the where label on cmdctrl_panics_recovered_total.
const (
	// PanicCommit is a mutation of a table: an action, a bundle, a
	// lobby step, a loop replay.
	PanicCommit = "commit"
	// PanicUndo is an undo.
	PanicUndo = "undo"
	// PanicRollback is putting a table back after a PanicCommit.
	PanicRollback = "rollback"
	// PanicRead is a read of a table under its lock: a snapshot, a list
	// of legal moves, the shutdown census.
	PanicRead = "read"
	// PanicRestorePoint is the trailing restore-point write.
	PanicRestorePoint = "restore_point"
	// PanicBoot is one restore point of a restore pass.
	PanicBoot = "boot_restore"
	// PanicBot is a bot runner, outside its policy.
	PanicBot = "bot"
	// PanicPolicy is a bot's policy; the runner plays its fallback move.
	PanicPolicy = "bot_policy"
	// PanicSocket is a socket's pumps, outside a table's lock.
	PanicSocket = "socket"
	// PanicLobby is a lobby sweep's or watcher's turn on one table.
	PanicLobby = "lobby"
	// PanicHTTP is an HTTP handler, which net/http recovers.
	PanicHTTP = "http"
)

var panicWheres = []string{
	PanicCommit, PanicUndo, PanicRollback, PanicRead, PanicRestorePoint, PanicBoot,
	PanicBot, PanicPolicy, PanicSocket, PanicLobby, PanicHTTP,
}

var (
	panicsRecovered = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "cmdctrl_panics_recovered_total",
		Help: "Panics the server recovered from, by where they were caught. Each is a bug, with an ERROR line and a stack in the log (an HTTP handler's stack is net/http's own line).",
	}, []string{"where"})
	tablesClosedByPanic = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "cmdctrl_tables_closed_by_panic_total",
		Help: "Tables closed because a panic left them in a state that could not be put back. Their files are kept, and a restart or POST /admin/capacity/restore-deferred brings them back.",
	})
	bootRestoreQuarantined = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "cmdctrl_boot_restore_quarantined_games",
		Help: "Tables left on disk, not restored, because they were busy when the server crashed in two of its last three crashes: set at boot, and again by a hot restore. Each stays until POST /admin/games/{id}/release-quarantine.",
	})
)

func init() {
	for _, w := range panicWheres {
		panicsRecovered.WithLabelValues(w)
	}
}

// PanicRecovered counts one recovered panic, by where (a Panic value).
func PanicRecovered(where string) { panicsRecovered.WithLabelValues(where).Inc() }

// TableClosedByPanic counts one table closed for a panic.
func TableClosedByPanic() { tablesClosedByPanic.Inc() }

// SetBootRestoreQuarantined sets the gauge of quarantined tables.
func SetBootRestoreQuarantined(n int) { bootRestoreQuarantined.Set(float64(n)) }
