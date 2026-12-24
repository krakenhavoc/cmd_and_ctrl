package schedule

// series.go is ADR 0215 §10's recurring games (slice 8 of #3321): our own
// weekly or every-other-week series, one plan per occurrence, and the
// regulars' standing RSVPs (migration 0045).
//
//   - A series is made with its first occurrence (Draft.EveryWeeks). It
//     keeps the weekday and the local time in the host's zone, so
//     "Fridays at 19:30 New York" stays 19:30 across a daylight-saving
//     change (§8).
//   - The next occurrence is made when the current one opens, is
//     cancelled on its own, or is missed (NextOccurrence). A series so
//     has one upcoming occurrence, which is all that counts against the
//     host's three upcoming plans, and each occurrence's RSVPs belong to
//     that one game.
//   - A regular ("Every week") is put in at the front of each new
//     occurrence's list, in the order they became regulars, before
//     anyone else, and kept until they withdraw, miss two occurrences in
//     a row, or the series ends.
//   - Ending a series cancels its upcoming occurrence and deletes the
//     series with its regulars.

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
)

// MaxMissed is how many occurrences in a row a regular may miss before
// their standing RSVP is dropped.
const MaxMissed = 2

// Series is one scheduled_series row.
type Series struct {
	ID         string
	HostUserID string
	Name       string
	Weekday    time.Weekday
	LocalTime  string
	Zone       string
	EveryWeeks int
	Players    int
	Length     int
	Options    string
	CreatedAt  time.Time
}

func insertSeries(ctx context.Context, tx *sql.Tx, p Plan, every int, opts string) (string, error) {
	loc, err := time.LoadLocation(p.Zone)
	if err != nil {
		return "", ErrBadZone
	}
	local := p.StartsAt.In(loc)
	id := uuid.NewString()
	_, err = tx.ExecContext(ctx, `INSERT INTO scheduled_series
		(id, host_user_id, name, weekday, local_time, zone, every_weeks, players, length_minutes, options, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, p.HostUserID, p.Name, int(local.Weekday()), local.Format("15:04"), p.Zone, every, p.Players,
		p.LengthMinutes, opts, ms(p.CreatedAt))
	return id, err
}

func readSeries(ctx context.Context, q querier, id string) (Series, error) {
	var (
		sr      Series
		weekday int
		made    int64
	)
	err := q.QueryRowContext(ctx, `SELECT id, host_user_id, name, weekday, local_time, zone, every_weeks, players,
		length_minutes, options, created_at FROM scheduled_series WHERE id = ?`, id).
		Scan(&sr.ID, &sr.HostUserID, &sr.Name, &weekday, &sr.LocalTime, &sr.Zone, &sr.EveryWeeks, &sr.Players,
			&sr.Length, &sr.Options, &made)
	if errors.Is(err, sql.ErrNoRows) {
		return Series{}, ErrNotSeries
	}
	sr.Weekday, sr.CreatedAt = time.Weekday(weekday), fromMS(made)
	return sr, err
}

// GetSeries reads a series.
func (s *Store) GetSeries(ctx context.Context, id string) (Series, error) {
	if id == "" {
		return Series{}, ErrNotSeries
	}
	return readSeries(ctx, s.db, id)
}

// NextStart is the series' first start after prev, every EveryWeeks
// weeks on its weekday at its local time in its zone, and at least
// MinAhead after now. prev may have been moved off the series' weekday
// (Update leaves the series alone), so the weeks count from the series'
// weekday nearest prev, at most three days either way: always later than
// prev. A moved plan's own slot is not stored, so a move of four days or
// more counts from the neighbouring week.
func (sr Series) NextStart(prev, now time.Time) time.Time {
	loc, err := time.LoadLocation(sr.Zone)
	if err != nil {
		loc = time.UTC
	}
	hh, mm := 0, 0
	if t, perr := time.Parse("15:04", sr.LocalTime); perr == nil {
		hh, mm = t.Hour(), t.Minute()
	}
	// Calendar dates in the zone, so a clock change can't shift the day.
	local := prev.In(loc)
	year, month, day := local.Date()
	day += (int(sr.Weekday)-int(local.Weekday())+10)%7 - 3
	step := 7 * max(1, sr.EveryWeeks)
	for {
		day += step
		next := time.Date(year, month, day, hh, mm, 0, 0, loc).UTC()
		if !next.Before(now.Add(MinAhead)) {
			return next.Truncate(time.Millisecond)
		}
	}
}

// NextOccurrence makes the occurrence after prev in its series, with the
// host holding seat 1 and the regulars in order behind them. It answers
// the new plan and true, or false when prev is a one-off, the series has
// ended, or its next occurrence already exists.
func (s *Store) NextOccurrence(ctx context.Context, now time.Time, prev Plan) (Plan, bool, error) {
	if prev.SeriesID == "" {
		return Plan{}, false, nil
	}
	s.mu.Lock()
	var (
		p    Plan
		made bool
	)
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		sr, err := readSeries(ctx, tx, prev.SeriesID)
		if errors.Is(err, ErrNotSeries) {
			return nil
		}
		if err != nil {
			return err
		}
		var waiting int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM scheduled_tables
			WHERE series_id = ? AND status = 'scheduled'`, sr.ID).Scan(&waiting); err != nil {
			return err
		}
		if waiting > 0 {
			return nil
		}
		hostDiscord, err := discordOf(ctx, tx, sr.HostUserID)
		if err != nil {
			return err
		}
		at := now.UTC().Truncate(time.Millisecond)
		p = Plan{
			ID: uuid.NewString(), HostUserID: sr.HostUserID, HostDiscordID: hostDiscord, Name: sr.Name,
			StartsAt: sr.NextStart(prev.StartsAt, now), LengthMinutes: sr.Length, Zone: sr.Zone,
			Players: sr.Players, Status: StatusScheduled, SeriesID: sr.ID, CreatedAt: at, UpdatedAt: at,
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO scheduled_tables
			(id, host_user_id, name, starts_at, length_minutes, zone, players, options, status, moves, series_id, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, 'scheduled', 0, ?, ?, ?)`,
			p.ID, p.HostUserID, p.Name, ms(p.StartsAt), p.LengthMinutes, p.Zone, p.Players, sr.Options,
			sr.ID, ms(at), ms(at)); err != nil {
			return err
		}
		list := []RSVP{{DiscordID: hostDiscord, UserID: sr.HostUserID, Source: SourceHost, State: StateSeat, At: at, UpdatedAt: at}}
		rows, err := tx.QueryContext(ctx, `SELECT r.user_id, COALESCE(i.subject, '') FROM series_regulars r
			LEFT JOIN identities i ON i.user_id = r.user_id AND i.provider = 'discord'
			WHERE r.series_id = ? ORDER BY r.created_at, r.user_id`, sr.ID)
		if err != nil {
			return err
		}
		n := 0
		for rows.Next() {
			var user, discordID string
			if err := rows.Scan(&user, &discordID); err != nil {
				_ = rows.Close()
				return err
			}
			if discordID == "" || user == sr.HostUserID {
				continue
			}
			n++
			// In front of anyone who reserves later: the plan was made
			// at `at`, and nobody else is on it yet.
			list = append(list, RSVP{DiscordID: discordID, UserID: user, Source: SourceSite, State: StateWaiting,
				At: at.Add(time.Duration(n) * time.Millisecond), UpdatedAt: at})
		}
		if err := rows.Close(); err != nil {
			return err
		}
		normalize(p.Players, list, at)
		made = true
		return saveList(ctx, tx, p.ID, nil, list)
	})
	s.mu.Unlock()
	if err != nil || !made {
		return Plan{}, false, err
	}
	got, _, gerr := s.Get(ctx, p.ID)
	if gerr == nil {
		p = got
	}
	return p, true, nil
}

// IsRegular reports whether user has a standing RSVP on series id.
func (s *Store) IsRegular(ctx context.Context, id, user string) (bool, error) {
	if id == "" || user == "" {
		return false, nil
	}
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM series_regulars WHERE series_id = ? AND user_id = ?`, id, user).Scan(&n)
	return n > 0, err
}

// Regulars counts series id's standing RSVPs.
func (s *Store) Regulars(ctx context.Context, id string) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM series_regulars WHERE series_id = ?`, id).Scan(&n)
	return n, err
}

// SetRegular is "Every week" on plan id's series: on makes user a
// regular (and the route reserves this occurrence too); off withdraws.
func (s *Store) SetRegular(ctx context.Context, now time.Time, id, user string, on bool) error {
	p, err := readPlan(ctx, s.db, id)
	if err != nil {
		return err
	}
	if p.SeriesID == "" {
		return ErrNotSeries
	}
	if p.HostUserID == user {
		return ErrIsHost
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !on {
		_, err = s.db.ExecContext(ctx, `DELETE FROM series_regulars WHERE series_id = ? AND user_id = ?`, p.SeriesID, user)
		return err
	}
	if _, err := readSeries(ctx, s.db, p.SeriesID); err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO series_regulars (series_id, user_id, missed, created_at) VALUES (?, ?, 0, ?)
		ON CONFLICT (series_id, user_id) DO NOTHING`, p.SeriesID, user, ms(now))
	return err
}

// EndSeries is the host ending plan id's series (§10): its upcoming
// occurrence is cancelled and the series is deleted with its regulars.
// It answers the cancelled occurrence's id, "" for none.
func (s *Store) EndSeries(ctx context.Context, now time.Time, id, actor string) (string, error) {
	p, err := readPlan(ctx, s.db, id)
	if err != nil {
		return "", err
	}
	if p.HostUserID != actor {
		return "", ErrNotHost
	}
	if p.SeriesID == "" {
		return "", ErrNotSeries
	}
	var upcoming []string
	rows, err := s.db.QueryContext(ctx, `SELECT id FROM scheduled_tables WHERE series_id = ? AND status = 'scheduled'`, p.SeriesID)
	if err != nil {
		return "", err
	}
	for rows.Next() {
		var u string
		if err := rows.Scan(&u); err != nil {
			_ = rows.Close()
			return "", err
		}
		upcoming = append(upcoming, u)
	}
	if err := rows.Close(); err != nil {
		return "", err
	}
	s.mu.Lock()
	_, err = s.db.ExecContext(ctx, `DELETE FROM scheduled_series WHERE id = ?`, p.SeriesID)
	if err == nil {
		_, err = s.db.ExecContext(ctx, `DELETE FROM series_regulars WHERE series_id = ?`, p.SeriesID)
	}
	s.mu.Unlock()
	if err != nil {
		return "", err
	}
	cancelled := ""
	for _, u := range upcoming {
		if _, _, cerr := s.Cancel(ctx, now, u, actor, false); cerr == nil {
			cancelled = u
		}
	}
	return cancelled, nil
}

// RecordAttendance is a settled occurrence's regulars counted (§10): a
// regular who sat down starts again from no misses; one whose hold
// lapsed, or who was not on the list, missed one; two in a row drop the
// standing RSVP. It answers the users dropped.
func (s *Store) RecordAttendance(ctx context.Context, p Plan, rs []RSVP) ([]string, error) {
	if p.SeriesID == "" {
		return nil, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.db.QueryContext(ctx, `SELECT user_id, missed FROM series_regulars WHERE series_id = ?`, p.SeriesID)
	if err != nil {
		return nil, err
	}
	missed := map[string]int{}
	for rows.Next() {
		var u string
		var n int
		if err := rows.Scan(&u, &n); err != nil {
			_ = rows.Close()
			return nil, err
		}
		missed[u] = n
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	came := map[string]bool{}
	for _, r := range rs {
		if r.State == StateSeated && r.UserID != "" {
			came[r.UserID] = true
		}
	}
	var dropped []string
	for u, n := range missed {
		switch {
		case came[u]:
			_, err = s.db.ExecContext(ctx, `UPDATE series_regulars SET missed = 0 WHERE series_id = ? AND user_id = ?`, p.SeriesID, u)
		case n+1 >= MaxMissed:
			dropped = append(dropped, u)
			_, err = s.db.ExecContext(ctx, `DELETE FROM series_regulars WHERE series_id = ? AND user_id = ?`, p.SeriesID, u)
		default:
			_, err = s.db.ExecContext(ctx, `UPDATE series_regulars SET missed = ? WHERE series_id = ? AND user_id = ?`, n+1, p.SeriesID, u)
		}
		if err != nil {
			return dropped, err
		}
	}
	return dropped, nil
}

// forgetSeries is account deletion's series part, in its transaction:
// the series user hosts go with their regulars, and every standing RSVP
// of theirs.
func forgetSeries(ctx context.Context, tx *sql.Tx, user string) (series, regulars int, err error) {
	res, err := tx.ExecContext(ctx, `DELETE FROM series_regulars WHERE user_id = ?
		OR series_id IN (SELECT id FROM scheduled_series WHERE host_user_id = ?)`, user, user)
	if err != nil {
		return 0, 0, err
	}
	regulars = affected(res)
	res, err = tx.ExecContext(ctx, `DELETE FROM scheduled_series WHERE host_user_id = ?`, user)
	if err != nil {
		return 0, regulars, err
	}
	return affected(res), regulars, nil
}
