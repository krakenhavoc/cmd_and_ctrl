package schedule

// saved.go is ADR 0215 slice 9 (#3321, owner decision 16): a host saves
// seats for friends, at scheduling or later from the plan's page, each
// confirmed by the friend through an in-app invite (ADR 0213 §8).
//
// A saved seat is a scheduled_saved row (migration 0049), not an RSVP:
// the friend has not said yes. It counts as a taken seat ahead of the
// list (Plan.Saved, Plan.listSeats), so nobody who reserves after it
// takes it. The friend answers with the ordinary routes: Reserve takes
// it, and their reservation is dated when it was saved, ahead of
// everyone who reserved since; Leave declines it, and the seat passes
// down the list. The host can take it back. At doors-open every seat
// still unanswered goes back to the list (Open).
//
// A seat can be saved only while one is free, so saving never moves
// anyone already holding a seat to the waitlist.

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
)

// SavedSeat is one seat saved for a friend on a plan.
type SavedSeat struct {
	UserID string
	// Name is the account's display name, read with the row.
	Name string
	At   time.Time
}

// cleanFriends is a Draft's friends, trimmed and without repeats: at
// most players-1 of them, none of them the host.
func cleanFriends(host string, friends []string, players int) ([]string, error) {
	seen := map[string]bool{}
	var out []string
	for _, f := range friends {
		f = strings.TrimSpace(f)
		if f == "" || seen[f] {
			continue
		}
		if f == host {
			return nil, ErrIsHost
		}
		seen[f] = true
		out = append(out, f)
	}
	if len(out) > players-1 {
		return nil, ErrTooManyFriends
	}
	return out, nil
}

func insertSaved(ctx context.Context, q querier, plan, user string, at time.Time) error {
	_, err := q.ExecContext(ctx,
		`INSERT INTO scheduled_saved (schedule_id, user_id, created_at) VALUES (?, ?, ?)`, plan, user, ms(at))
	return err
}

// takeSaved removes the seat saved for user on p, if there is one, and
// answers when it was saved.
func takeSaved(ctx context.Context, tx *sql.Tx, p *Plan, user string) (time.Time, bool, error) {
	var at int64
	err := tx.QueryRowContext(ctx, `DELETE FROM scheduled_saved WHERE schedule_id = ? AND user_id = ?
		RETURNING created_at`, p.ID, user).Scan(&at)
	if errors.Is(err, sql.ErrNoRows) {
		return time.Time{}, false, nil
	}
	if err != nil {
		return time.Time{}, false, err
	}
	if p.Saved > 0 {
		p.Saved--
	}
	return fromMS(at), true, nil
}

// Save is the host saving a seat on plan id for friend (a users(id)),
// before the doors open. The caller has checked they are friends. Saving
// it again changes nothing.
func (s *Store) Save(ctx context.Context, now time.Time, id, actor, friend string) (Plan, []RSVP, error) {
	return s.change(ctx, id, func(tx *sql.Tx, p *Plan, rs *[]RSVP) error {
		if p.HostUserID != actor {
			return ErrNotHost
		}
		if err := waiting(*p, now); err != nil {
			return err
		}
		if friend == actor {
			return ErrIsHost
		}
		discordID, err := discordOf(ctx, tx, friend)
		if err != nil {
			return err
		}
		for _, r := range *rs {
			if r.UserID == friend || r.DiscordID == discordID {
				return ErrOnList
			}
		}
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM scheduled_saved WHERE schedule_id = ? AND user_id = ?`,
			p.ID, friend).Scan(&n); err != nil {
			return err
		}
		if n > 0 {
			return nil
		}
		seats := 0
		for _, r := range *rs {
			if r.State == StateSeat {
				seats++
			}
		}
		if seats+p.Saved >= p.Players {
			return ErrNoSeatToSave
		}
		if err := insertSaved(ctx, tx, p.ID, friend, now); err != nil {
			return err
		}
		p.Saved++
		normalize(p.listSeats(), *rs, now)
		return nil
	})
}

// Unsave is the host taking back the seat saved for friend on plan id;
// it passes down the list.
func (s *Store) Unsave(ctx context.Context, now time.Time, id, actor, friend string) (Plan, []RSVP, error) {
	return s.change(ctx, id, func(tx *sql.Tx, p *Plan, rs *[]RSVP) error {
		if p.HostUserID != actor {
			return ErrNotHost
		}
		if p.Status != StatusScheduled {
			return ErrClosed
		}
		_, ok, err := takeSaved(ctx, tx, p, friend)
		if err != nil {
			return err
		}
		if !ok {
			return ErrNotSaved
		}
		normalize(p.listSeats(), *rs, now)
		return nil
	})
}

// SavedOn reads the seats saved on plan id, oldest first.
func (s *Store) SavedOn(ctx context.Context, id string) ([]SavedSeat, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT v.user_id, COALESCE(u.display_name, ''), v.created_at
		FROM scheduled_saved v LEFT JOIN users u ON u.id = v.user_id
		WHERE v.schedule_id = ? ORDER BY v.created_at, v.user_id`, id)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []SavedSeat
	for rows.Next() {
		var (
			v  SavedSeat
			at int64
		)
		if err := rows.Scan(&v.UserID, &v.Name, &at); err != nil {
			return nil, err
		}
		v.At = fromMS(at)
		out = append(out, v)
	}
	return out, rows.Err()
}

// SavedFor reads the plans still waiting for their doors that saved user
// a seat, by start.
func (s *Store) SavedFor(ctx context.Context, user string) ([]Listing, error) {
	return s.listWhere(ctx, `p.status = 'scheduled'
		AND p.id IN (SELECT schedule_id FROM scheduled_saved WHERE user_id = ?)`, user)
}

// SavedAtFor is when each seat saved for user was saved, by plan, on the
// plans still waiting for their doors.
func (s *Store) SavedAtFor(ctx context.Context, user string) (map[string]time.Time, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT v.schedule_id, v.created_at FROM scheduled_saved v
		JOIN scheduled_tables p ON p.id = v.schedule_id
		WHERE p.status = 'scheduled' AND v.user_id = ?`, user)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := map[string]time.Time{}
	for rows.Next() {
		var (
			plan string
			at   int64
		)
		if err := rows.Scan(&plan, &at); err != nil {
			return nil, err
		}
		out[plan] = fromMS(at)
	}
	return out, rows.Err()
}

// DropSavedBetween drops every seat either person saved for the other on
// a plan still waiting, when a block or an unfriend comes between them
// (ADR 0213 §3). It answers the plans it changed.
func (s *Store) DropSavedBetween(ctx context.Context, now time.Time, a, b string) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT v.schedule_id, v.user_id FROM scheduled_saved v
		JOIN scheduled_tables p ON p.id = v.schedule_id
		WHERE p.status = 'scheduled' AND ((p.host_user_id = ? AND v.user_id = ?) OR (p.host_user_id = ? AND v.user_id = ?))`,
		a, b, b, a)
	if err != nil {
		return nil, err
	}
	type pair struct{ plan, user string }
	var drop []pair
	for rows.Next() {
		var x pair
		if err := rows.Scan(&x.plan, &x.user); err != nil {
			_ = rows.Close()
			return nil, err
		}
		drop = append(drop, x)
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	var changed []string
	for _, x := range drop {
		_, _, err := s.change(ctx, x.plan, func(tx *sql.Tx, p *Plan, rs *[]RSVP) error {
			if _, ok, err := takeSaved(ctx, tx, p, x.user); err != nil || !ok {
				return err
			}
			if p.Status == StatusScheduled {
				normalize(p.listSeats(), *rs, now)
			}
			return nil
		})
		if err != nil && !errors.Is(err, ErrNotFound) {
			return changed, err
		}
		if err == nil {
			changed = append(changed, x.plan)
		}
	}
	return changed, nil
}
