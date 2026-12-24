package game

// death_stops.go — ADR 0241's amendment of 2026-12-23: a static that keeps
// creatures from dying, or their deaths from triggering anything, says so
// as data. A replacement's AppliesTo and a suppressor's Suppresses are
// closures, so a seat counting what its sacrifices drain could read
// neither.

// DeathStopWhose is whose creatures a DeathStop reaches, seen from the
// permanent that carries it.
type DeathStopWhose string

const (
	// DeathStopAll is every player's: Rest in Peace, Hushbringer.
	DeathStopAll DeathStopWhose = "all"
	// DeathStopOpponents is an opponent's, by the graveyard (Leyline of
	// the Void) or by control (Kalitas, Traitor of Ghet).
	DeathStopOpponents DeathStopWhose = "opponents"
	// DeathStopYours is the permanent's controller's: Forbidden Crypt.
	DeathStopYours DeathStopWhose = "yours"
)

// DeathStop says that while its permanent is out, some or all of the
// creatures it names go elsewhere than a graveyard when they would die
// (CR 614.1a, CR 700.4), or die and cause no ability to trigger. A clause
// that narrows it further (Sanctifier en-Vec's black or red) is not
// described: the stop is an upper bound. The zero value stops nothing.
//
// It is printed metadata, set by the shared builders and read by the
// ability rows; the engine never decides anything by it.
type DeathStop struct {
	Whose DeathStopWhose
	// NontokenOnly leaves tokens alone: "a card", "a nontoken creature".
	NontokenOnly bool
}
