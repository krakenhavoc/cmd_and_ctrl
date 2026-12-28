package lobby

// settings.go: the lobby's half of the table-settings surface
// (ADR 0075 §2.3).
//
// Two surfaces change one struct. PATCH /games/{id}/settings is this
// one, and it works in the lobby AND on a live game — the split in the
// ADR's prose ("lobby phase: PATCH; mid-game: the action") is about
// where a client naturally is, not about what the server accepts. A
// host sitting on the lobby page of a running table should not have to
// open the board to turn undos back on.
//
// The mutation itself is the engine's (game.UpdateSettings). What this
// file adds is what the engine deliberately does not have: the room, so
// the change lands in the replay stream and reaches every connected
// client, and the lobby's lock, so it is serialised against a join or a
// start happening at the same moment.
//
// It does NOT decide who may call it. That is CanManageTable, asked at
// the HTTP edge before this is reached (host.go).

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/deck"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// UpdateSettings applies patch to the game's table settings and
// broadcasts the result. actor is the player who asked, uuid.Nil for
// the server admin; it is recorded on the EventSettingsChanged the
// engine emits, which is what lets the log name them.
//
// Errors are the engine's verbatim — game.ErrInvalidSetting for a
// value out of range, game.ErrStartingLifeLocked,
// game.ErrFreeMulliganLocked or game.ErrPlanechaseLocked for a change after Start — so the HTTP layer can map them to 400 and 422
// without this layer inventing its own vocabulary.
//
// Deliberately routed through applyLocked (ApplyExternal) rather than
// Apply: a settings change is not a play and mints no undo entry
// (ADR 0075 §2.3). An undo must not be able to take back the change
// that was meant to stop it.
func (l *Lobby) UpdateSettings(id, actor uuid.UUID, patch game.SettingsPatch) (game.TableSettings, error) {
	// Registered before the lock defer so it runs after l.mu is
	// released — see applyLocked.
	var broadcast func()
	defer func() {
		if broadcast != nil {
			broadcast()
		}
	}()
	// ADR 0231: the Archenemy option is built in the engine but not
	// offered at a table until its team map and client slices land.
	if patch.TurnsOnArchenemy() {
		return game.TableSettings{}, game.ErrArchenemyNotOffered
	}
	// ADR 0248 §7: and Two-Headed Giant, until shared team turns and its
	// client slices land (twoHeadedGiantOffered, which GET /config also
	// reports).
	if patch.TurnsOnTwoHeadedGiant() && !twoHeadedGiantOffered {
		return game.TableSettings{}, game.ErrTwoHeadedGiantNotOffered
	}
	// ADR 0250 §7: and Emperor, until the board draws six seats
	// (game.EmperorOffered, which GET /config also reports).
	if patch.TurnsOnEmperor() && !emperorOffered {
		return game.TableSettings{}, game.ErrEmperorNotOffered
	}
	// ADR 0252 §1: and Star (game.StarOffered).
	if patch.TurnsOnStar() && !starOffered {
		return game.TableSettings{}, game.ErrStarNotOffered
	}
	// ADR 0250 §12: and any Emperor layout but two teams of three, until
	// the board draws more than five opponents and ADR 0148 weighs a
	// larger table (game.EmperorLayoutOffered).
	if patch.AsksForEmperorLayout() && !game.EmperorLayoutOffered {
		return game.TableSettings{}, game.ErrEmperorLayoutNotOffered
	}
	l.mu.Lock()
	defer l.mu.Unlock()

	entry, ok := l.games[id]
	if !ok {
		return game.TableSettings{}, ErrGameNotFound
	}

	// ADR 0222 §1: a format is chosen when the table is made. It may
	// still change in the lobby, but not once a seat has a deck, which
	// was checked against the format the table had.
	if patch.Format != nil && patch.Format.Spec().Format != entry.room.Game.TableSettingsSnapshot().EffectiveFormat() {
		for _, seat := range entry.meta.Players {
			if seat.DeckUploaded {
				return game.TableSettings{}, ErrFormatDecksLoaded
			}
		}
	}

	// Seam S7-32: a seated deck may hold cards only a Casual table
	// accepts, so the option is not turned off under it. Turning it on
	// is always allowed: every deck legal without it is legal with it.
	if patch.Casual != nil && !*patch.Casual && entry.room.Game.TableSettingsSnapshot().Casual {
		for _, seat := range entry.meta.Players {
			if seat.DeckUploaded {
				return game.TableSettings{}, ErrCasualDecksLoaded
			}
		}
	}

	var err error
	if broadcast, err = l.applyLocked(id, entry, func() error {
		return entry.room.Game.UpdateSettings(actor, patch)
	}); err != nil {
		return game.TableSettings{}, err
	}
	syncFormatLocked(entry)
	// ADR 0211 §1: the host's change keeps the table open; the
	// server admin's (actor uuid.Nil) does not.
	if actor != uuid.Nil {
		l.touchLocked(entry)
	}
	// Read back rather than reconstruct from the patch: the answer is
	// the whole struct, including the fields the patch left alone, and
	// including any the engine is entitled to adjust on its way
	// through.
	return entry.room.Game.TableSettingsSnapshot(), nil
}

// Settings reads the game's table settings without changing them, for
// GET /games/{id}/settings (#3499). Who may ask is the HTTP edge's
// question (canReadTableSettings), as it is for UpdateSettings.
func (l *Lobby) Settings(id uuid.UUID) (game.TableSettings, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	entry, ok := l.games[id]
	if !ok {
		return game.TableSettings{}, ErrGameNotFound
	}
	return entry.room.Game.TableSettingsSnapshot(), nil
}

// twoHeadedGiantOffered is whether this server lets a table turn the
// Two-Headed Giant option on (#8521, ADR 0248). It was false until the
// engine's shared team turns (ADR 0248 §7), the defending teammate's
// blocks (CR 805.10d) and the client's team readout were built; while
// false the lobby refuses the option with
// game.ErrTwoHeadedGiantNotOffered, as it does Archenemy, and GET
// /config tells the client not to draw it.
const twoHeadedGiantOffered = true

// emperorOffered is game.EmperorOffered, the one switch for the Emperor
// option (#8523, ADR 0250 §7), which GET /config reports.
const emperorOffered = game.EmperorOffered

// emperorLayoutOffered is whether a Casual Emperor table may pick a
// larger layout (game.EmperorLayoutOffered, ADR 0250 §12, #9491), which
// GET /config reports as features.emperor_layout.
const emperorLayoutOffered = emperorOffered && game.EmperorLayoutOffered

// starOffered is game.StarOffered, the one switch for the Star option
// (#8524, ADR 0252 §1), which GET /config reports.
const starOffered = game.StarOffered

// syncFormatLocked copies the table's format and its seat cap from the
// engine's settings onto the entry's meta (ADR 0222 §1). The engine is
// the authority; the meta is a cache for the table list and the join
// page. A Commander table's meta carries neither field. Callers hold
// l.mu.
func syncFormatLocked(entry *gameEntry) {
	settings := entry.room.Game.TableSettingsSnapshot()
	spec := settings.FormatSpec()
	entry.meta.Format, entry.meta.BestOf = "", 0
	// ADR 0248: whether the seats pair into teams, for the lobby list.
	entry.meta.TwoHeadedGiant = settings.TwoHeadedGiant
	// ADR 0250: and into teams of three around an emperor.
	entry.meta.Emperor = settings.Emperor
	// ADR 0252: and five seats, each with two enemies.
	entry.meta.Star = settings.Star
	// ADR 0222 §3: and the match length, for a best-of-three.
	if n := settings.EffectiveBestOf(); n > 1 {
		entry.meta.BestOf = n
	}
	if spec.Format != game.FormatCommander {
		entry.meta.Format = string(spec.Format)
	}
	syncSeatsLocked(entry)
}

// syncSeatsLocked copies the table's seat count and its held seats onto
// the entry's meta, after its settings or its plan change. The cap is the
// format's, an Emperor table's six (ADR 0250 §1), a Star table's five
// (ADR 0252 §1), or a scheduled table's players. Callers hold l.mu.
func syncSeatsLocked(entry *gameEntry) {
	entry.meta.MaxSeats, entry.meta.HeldSeats, entry.meta.HeldUntil = 0, heldLocked(entry), 0
	if n := seatCapLocked(entry); n != game.MaxPlayers {
		entry.meta.MaxSeats = n
	}
	if entry.meta.HeldSeats > 0 {
		entry.meta.HeldUntil = lastHoldLocked(entry).UnixMilli()
	}
}

// DeckTable is what a deck seated at the table is checked against: its
// format (ADR 0222 §2) and its Casual option (seam S7-32). Every deck
// route reads it, a bot seat's included.
func (l *Lobby) DeckTable(id uuid.UUID) (deck.Table, error) {
	s, err := l.Settings(id)
	if err != nil {
		return deck.Table{}, err
	}
	return deck.TableOf(s), nil
}

// Format is the table's format, for the deck routes: a deck is checked
// against the format of the table it is seated at (ADR 0222 §2).
func (l *Lobby) Format(id uuid.UUID) (game.Format, error) {
	s, err := l.Settings(id)
	if err != nil {
		return "", err
	}
	return s.EffectiveFormat(), nil
}
