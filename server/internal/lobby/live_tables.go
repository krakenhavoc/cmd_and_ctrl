package lobby

import (
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/ws"
)

// LiveTable is one table the lobby holds in memory, as the admin views
// read it (ADR 0124 §5): the overlay a database row cannot give, and
// the only source for a practice table, which has no row.
//
// Unlike metrics.Table it carries names and user IDs. It is served
// only to an admin, through the admin views, and never reaches the
// metrics package (ADR 0123's rule).
type LiveTable struct {
	ID   uuid.UUID
	Name string
	// CreatedAt is when the table was created: the only time a
	// practice table, which has no row, can be sorted or shown by.
	CreatedAt time.Time
	// State is the lobby's cached lifecycle state, as MetricsTables
	// reads it: "lobby", "active" or "ended".
	State    string
	Archived bool
	Practice bool
	Seats    []LiveSeat
	// ClosedReason is why the idle sweep closed the table (ADR 0211
	// §4), "" for an open table and an admin's archive.
	ClosedReason string
}

// LiveSeat is one seat of a LiveTable.
type LiveSeat struct {
	Seat     int
	PlayerID uuid.UUID
	// Kind is metrics.SeatHuman, SeatBot or SeatAgent: the same three
	// kinds as cmdctrl_seats{kind}.
	Kind string
	// UserID is the signed-in person holding the seat, or "" for a
	// guest, a bot, an agent, or a Discord seat still waiting for its
	// person to sign in again.
	UserID string
	// Name is the seat label (SeatInfo.Name), and DisplayName the
	// Discord name a Discord seat carries (SeatInfo.DisplayName), ""
	// for any other seat.
	Name        string
	DisplayName string
	BotTier     string // a bot's tier, "" otherwise
	AgentClient string // an agent's normalised client name, "" otherwise
	Host        bool
	// DeckName is the seat's deck (SeatInfo.DeckName), "" before one
	// is uploaded.
	DeckName string
	// DiscordPending is a Discord seat whose person has no users row
	// yet (seats.pending_discord_id, seatRecords' rule). The snowflake
	// itself is not copied.
	DiscordPending bool
	// Removed is a seat an admin removed from a game that was under way
	// (game.Player.Removed, #3093): the person did not leave, they were
	// taken out, and the admin views say so.
	Removed bool
}

// LiveTables copies every table the lobby holds, practice tables
// included and marked, for the admin views (ADR 0124 §5). It is
// MetricsTables' sibling and keeps its rule: it copies under l.mu
// only, reads the entry's cached lifecycle state, takes no room or
// game lock, and writes nothing. A caller that also wants the hub's
// sockets reads them before or after, never while holding this.
func (l *Lobby) LiveTables() []LiveTable {
	l.mu.Lock()
	out := make([]LiveTable, 0, len(l.games))
	// Parallel to out: the room of each table that has started, nil for
	// the rest, so the engine's Removed flag can be read once l.mu is let
	// go (#3113). A game lock is never taken under l.mu here.
	rooms := make([]*ws.Room, 0, len(l.games))
	for _, e := range l.games {
		t := LiveTable{
			ID:        e.meta.ID,
			Name:      e.meta.Name,
			CreatedAt: e.meta.CreatedAt,
			State:     e.meta.State,
			Archived:  e.meta.Archived(),
			Practice:  e.practice,
			Seats:     make([]LiveSeat, 0, len(e.meta.Players)),
			// ADR 0211 §5: the admin views show why it closed.
			ClosedReason: e.closedReason,
		}
		for _, s := range e.meta.Players {
			seat := LiveSeat{
				Seat:        s.Seat,
				PlayerID:    s.PlayerID,
				Kind:        seatKind(s),
				UserID:      s.UserID,
				Name:        s.Name,
				DisplayName: s.DisplayName,
				Host:        s.IsHost,
				DeckName:    s.deckNameOnRecord(),
				// The same rule seatRecords writes the column by.
				DiscordPending: s.UserID == "" && s.DiscordID != "",
			}
			if s.IsBot {
				seat.BotTier = s.BotTier
			}
			if s.IsAgent {
				seat.AgentClient = s.AgentClient
			}
			t.Seats = append(t.Seats, seat)
		}
		out = append(out, t)
		if e.meta.State != string(game.StateLobby) && e.room != nil {
			rooms = append(rooms, e.room)
		} else {
			rooms = append(rooms, nil)
		}
	}
	l.mu.Unlock()
	for i, room := range rooms {
		if room == nil {
			continue
		}
		for j := range out[i].Seats {
			out[i].Seats[j].Removed = room.Game.SeatMarkedRemoved(out[i].Seats[j].PlayerID)
		}
	}
	return out
}
