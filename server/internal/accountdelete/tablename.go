package accountdelete

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// TableRef is a table whose name the deletion changed, and its new name.
type TableRef struct {
	GameID string
	Name   string
}

// CleanTableName takes a deleted person's names out of a table's name
// (#8242). A name counts as a whole word in any case, because a host may
// have typed it. One that is only part of a longer name in others, the
// players who stay, is theirs. A one-letter name is also a word, so it
// counts only where a generated table name puts its creator.
func CleanTableName(table string, former, others []string) string {
	former = slices.Clone(former)
	slices.SortStableFunc(former, func(a, b string) int { return len(b) - len(a) })
	keep := append(slices.Clone(others), DeletedPlayerName)
	for _, name := range former {
		name = strings.TrimSpace(name)
		if name == "" || name == DeletedPlayerName {
			continue
		}
		for at := 0; at+len(name) <= len(table); {
			end := at + len(name)
			if !wordAt(table, name, at) || insideLonger(table, at, end, keep) ||
				utf8.RuneCountInString(name) == 1 && !creatorAt(table, at, end) {
				_, size := utf8.DecodeRuneInString(table[at:])
				at += size
				continue
			}
			table = table[:at] + DeletedPlayerName + table[end:]
			at += len(DeletedPlayerName)
		}
	}
	return table
}

// wordAt reports whether name stands at text[at:] as a whole word.
func wordAt(text, name string, at int) bool {
	end := at + len(name)
	if !strings.EqualFold(text[at:end], name) {
		return false
	}
	inWord := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r) }
	first, _ := utf8.DecodeRuneInString(name)
	last, _ := utf8.DecodeLastRuneInString(name)
	before, _ := utf8.DecodeLastRuneInString(text[:at])
	after, _ := utf8.DecodeRuneInString(text[end:])
	return !(inWord(first) && inWord(before)) && !(inWord(last) && inWord(after))
}

// insideLonger reports whether text[from:to] is a piece of a longer name.
func insideLonger(text string, from, to int, names []string) bool {
	for _, n := range names {
		if len(n) <= to-from {
			continue
		}
		for at := max(0, to-len(n)); at <= from && at+len(n) <= len(text); at++ {
			if strings.EqualFold(text[at:at+len(n)], n) {
				return true
			}
		}
	}
	return false
}

// creatorAt reports whether text[at:end] is where a generated name has its
// creator: "X's ...", "X and the ..." or "... Versus X".
func creatorAt(text string, at, end int) bool {
	rest := text[end:]
	return strings.HasPrefix(rest, "'s ") || strings.HasPrefix(rest, "’s ") ||
		at == 0 && strings.HasPrefix(rest, " and the ") || strings.HasSuffix(text[:at], " Versus ")
}

// Execer is a database or a transaction.
type Execer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// RenameTable changes a table's name where the database has it: the game,
// and the player reports filed at it. A table no longer called old is left
// alone.
func RenameTable(ctx context.Context, db Execer, gameID, old, name string) error {
	for _, q := range []string{
		`UPDATE games SET name = ? WHERE id = ? AND name = ?`,
		`UPDATE player_reports SET game_name = ? WHERE game_id = ? AND game_name = ?`,
	} {
		if _, err := db.ExecContext(ctx, q, name, gameID, old); err != nil {
			return fmt.Errorf("accountdelete: rename table: %w", err)
		}
	}
	return nil
}

// cleanTables takes the person's names out of the names of the tables they
// sat at, created or hosted. It runs before anything else forgets a name.
func cleanTables(ctx context.Context, tx *sql.Tx, uid, subject string) ([]TableRef, error) {
	texts := func(q string, args ...any) ([]string, error) {
		rows, err := tx.QueryContext(ctx, q, args...)
		if err != nil {
			return nil, err
		}
		defer func() { _ = rows.Close() }()
		var out []string
		for rows.Next() {
			var s sql.NullString
			if err := rows.Scan(&s); err != nil {
				return nil, err
			}
			out = append(out, s.String)
		}
		return out, rows.Err()
	}
	const theirs = `(user_id = ? OR (? <> '' AND pending_discord_id = ?))`
	former, err := texts(`SELECT display_name FROM users WHERE id = ?
		UNION SELECT display_name FROM identities WHERE user_id = ?
		UNION SELECT guest_name FROM seats WHERE `+theirs, uid, uid, uid, subject, subject)
	if err != nil {
		return nil, fmt.Errorf("accountdelete: read names: %w", err)
	}
	ids, err := texts(`SELECT id FROM games WHERE created_by = ? OR (? <> '' AND host_discord_id = ?)
		UNION SELECT game_id FROM seats WHERE `+theirs, uid, subject, subject, uid, subject, subject)
	if err != nil {
		return nil, fmt.Errorf("accountdelete: read tables: %w", err)
	}
	var out []TableRef
	for _, id := range ids {
		var old string
		if err := tx.QueryRowContext(ctx, `SELECT name FROM games WHERE id = ?`, id).Scan(&old); err != nil {
			return nil, fmt.Errorf("accountdelete: read table name: %w", err)
		}
		others, err := texts(`SELECT guest_name FROM seats WHERE game_id = ? AND NOT COALESCE(`+theirs+`, 0)`, id, uid, subject, subject)
		if err != nil {
			return nil, fmt.Errorf("accountdelete: read names: %w", err)
		}
		name := CleanTableName(old, former, others)
		if name == old {
			continue
		}
		if err := RenameTable(ctx, tx, id, old, name); err != nil {
			return nil, err
		}
		out = append(out, TableRef{GameID: id, Name: name})
	}
	return out, nil
}
