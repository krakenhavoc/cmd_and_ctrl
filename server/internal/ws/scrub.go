package ws

// scrub.go removes a person's identity from a finished game's files on
// disk (account deletion, ADR 0149, #2983, #7969).
//
// A game leaves three files under the data root: games/<id>.json (the
// last view, written for crash forensics), replays/<id>.jsonl (one full
// unfiltered view per commit, .zst once the table is quiet) and restore/<id>.json (the engine
// snapshot, kept for EndedTableRetention). All three are JSON. The name
// stands in them in three ways, each scrubbed its own way:
//
//   - On an object about the player, beside their id. Found by the id.
//   - In a log entry's rendered line. Found by where the line puts a
//     player's name (protocol.RenameSeatsInLogText), so another player or
//     a card with the same name, or one that contains it, is left alone.
//     A line that cannot be read that way and may hold the name is
//     replaced whole (lineNotShown).
//   - In a sentence written while the game ran: a prompt's question, an
//     option's or a stack item's label, a vote. Nothing there says which
//     words are a name, so it is searched for as a whole word.
//
// Names are learned from the files themselves, so the replay is read
// first: once the live game has been anonymised it alone still has the
// old one.

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/replayfile"
)

// identityKeys are the keys on a player object that identify a person
// beyond the seat itself. The snake_case spellings are the wire view's;
// the camelCase ones are the engine snapshot's (game.PlayerSnapshot).
var identityKeys = []string{
	"discord_id", "discord_avatar_hash", "display_name", "playmat_url", "playmat_wash", "game_name",
	"discordId", "discordAvatarHash", "displayName",
}

// skipKeys are the keys whose words are the cards' or the engine's and
// never a player's name, spelled as plainKey spells them. Nothing under
// them is read or changed.
var skipKeys = map[string]bool{
	"oracletext": true, "typeline": true, "flavortext": true, "manacost": true,
	"keywords": true, "words": true, "types": true, "subtypes": true, "supertypes": true,
	"lastknowntypes": true, "lastknownsubtypes": true, "lastknownsupertypes": true,
	"lastknownkeywords": true, "lastknowncolors": true,
	"publicnames": true, "namesthen": true, "setname": true, "artist": true,
	"wordvocabulary": true, "namevocabulary": true, "typeoptions": true,
}

// nameKeySuffixes end the keys whose whole value may be a player's name.
// Under any other key a value of one word is an identifier or a type.
var nameKeySuffixes = []string{
	"name", "names", "label", "labels", "choice", "votes", "text", "question", "reason",
	"net", "effect", "note", "notes", "hint", "why", "prompt", "answer",
}

func plainKey(k string) string { return strings.ToLower(strings.ReplaceAll(k, "_", "")) }

const (
	// lineNotShown replaces text that may name the person and cannot be
	// told apart from text that does not.
	lineNotShown = "Not shown: this may have named a deleted player"
	// somePlayer stands for a name the person shares with another player or
	// with a card, where nothing says which of them was meant.
	somePlayer = "a player"
)

// scrubber scrubs the files of one game. It remembers the names it has
// seen and the log entries it has done, because a replay repeats its last
// two hundred entries on every line.
type scrubber struct {
	ids  map[string]bool // the player ids to scrub
	name string          // what they are called from now on

	names  []string        // what they were called, longest first
	others map[string]bool // the other seats' names
	cards  map[string]bool // card names that contain one of names

	seats []frameSeat // the seats of the document being scrubbed
	done  map[string]scrubbedEntry

	files    int // files with something to scrub
	notShown int // log entries replaced by lineNotShown
}

type frameSeat struct {
	gone bool
	name string
}

type scrubbedEntry struct {
	text, label, choice string
	votes               []string
}

func newScrubber(players []uuid.UUID, name string, former ...string) *scrubber {
	s := &scrubber{
		ids: make(map[string]bool, len(players)), name: name,
		others: map[string]bool{}, cards: map[string]bool{}, done: map[string]scrubbedEntry{},
	}
	for _, p := range players {
		s.ids[p.String()] = true
	}
	for _, n := range former {
		s.addName(n)
	}
	return s
}

func (s *scrubber) addName(n string) {
	if strings.TrimSpace(n) == "" || n == s.name || slices.Contains(s.names, n) {
		return
	}
	s.names = append(s.names, n)
	slices.SortStableFunc(s.names, func(a, b string) int { return len(b) - len(a) })
}

// learn collects the names in a document before anything in it changes.
func (s *scrubber) learn(v any) {
	s.seats = nil
	doc, _ := v.(map[string]any)
	view, _ := doc["game"].(map[string]any)
	seats, _ := view["seats"].([]any)
	for _, c := range seats {
		p, _ := c.(map[string]any)
		id, _ := p["id"].(string)
		name, _ := p["name"].(string)
		s.seats = append(s.seats, frameSeat{gone: s.ids[id], name: name})
	}
	s.learnPlayers(v)
	if len(s.names) > 0 {
		s.learnCards(v)
	}
}

func (s *scrubber) learnPlayers(v any) {
	switch x := v.(type) {
	case map[string]any:
		if id, _ := x["id"].(string); s.ids[id] {
			for _, k := range []string{"name", "display_name", "displayName"} {
				n, _ := x[k].(string)
				s.addName(n)
			}
		}
		for k, c := range x {
			if list, ok := c.([]any); ok && (k == "seats" || k == "players") {
				s.learnOthers(list)
			}
			s.learnPlayers(c)
		}
	case []any:
		for _, c := range x {
			s.learnPlayers(c)
		}
	}
}

func (s *scrubber) learnOthers(list []any) {
	for _, c := range list {
		p, _ := c.(map[string]any)
		id, _ := p["id"].(string)
		if name, _ := p["name"].(string); id != "" && name != "" && !s.ids[id] {
			s.others[name] = true
		}
	}
}

func isCard(x map[string]any) bool {
	_, wire := x["type_line"]
	_, engine := x["typeLine"]
	return wire || engine
}

func (s *scrubber) learnCards(v any) {
	switch x := v.(type) {
	case map[string]any:
		if n, _ := x["name"].(string); n != "" && !s.cards[n] && isCard(x) && s.holds(n) {
			s.cards[n] = true
		}
		for _, c := range x {
			s.learnCards(c)
		}
	case []any:
		for _, c := range x {
			s.learnCards(c)
		}
	}
}

func (s *scrubber) holds(text string) bool {
	return slices.ContainsFunc(s.names, func(n string) bool { return strings.Contains(text, n) })
}

// findName returns where name next stands in text as a whole word, at or
// after from, or -1.
func findName(text, name string, from int) int {
	inWord := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r) }
	first, _ := utf8.DecodeRuneInString(name)
	last, _ := utf8.DecodeLastRuneInString(name)
	for from <= len(text) {
		i := strings.Index(text[from:], name)
		if i < 0 {
			return -1
		}
		i += from
		before, _ := utf8.DecodeLastRuneInString(text[:i])
		after, _ := utf8.DecodeRuneInString(text[i+len(name):])
		if !(inWord(first) && inWord(before)) && !(inWord(last) && inWord(after)) {
			return i
		}
		from = i + 1
	}
	return -1
}

// within reports whether text[from:to] is part of an occurrence of whole.
func within(text string, from, to int, whole string) bool {
	for at := max(0, to-len(whole)); at <= from; at++ {
		if strings.HasPrefix(text[at:], whole) {
			return true
		}
	}
	return false
}

// partOfAnother reports whether the name at text[from:to] is only a piece
// of a longer name: another player's, a card's, or what a scrub writes.
func (s *scrubber) partOfAnother(text string, from, to int) bool {
	longer := func(n string) bool { return len(n) > to-from && within(text, from, to, n) }
	if longer(s.name) || longer(somePlayer) || longer(lineNotShown) {
		return true
	}
	for _, set := range []map[string]bool{s.others, s.cards} {
		for n := range set {
			if longer(n) {
				return true
			}
		}
	}
	return false
}

// sentence replaces the names in free text.
func (s *scrubber) sentence(text string) string {
	for _, n := range s.names {
		now := s.name
		if s.others[n] || s.cards[n] {
			now = somePlayer
		}
		for at := findName(text, n, 0); at >= 0; at = findName(text, n, at) {
			end := at + len(n)
			if s.partOfAnother(text, at, end) {
				at = end
				continue
			}
			// One letter is also a word or an initial.
			if utf8.RuneCountInString(n) == 1 && text != n {
				return lineNotShown
			}
			text = text[:at] + now + text[end:]
			at += len(now)
		}
	}
	return text
}

// value is sentence for the string under key k of x.
func (s *scrubber) value(x map[string]any, k, text string) string {
	if !s.holds(text) {
		return text
	}
	key := plainKey(k)
	if !strings.ContainsRune(text, ' ') || slices.Contains(s.names, text) {
		if !slices.ContainsFunc(nameKeySuffixes, func(end string) bool { return strings.HasSuffix(key, end) }) {
			return text
		}
	}
	if strings.HasSuffix(key, "name") {
		// Who or what this names is settled by its own object: a card, or
		// a seat that is not one of ids.
		id, _ := x["id"].(string)
		if k == "name" && (isCard(x) || id != "") || s.cards[text] {
			return text
		}
	}
	return s.sentence(text)
}

// scrub rewrites v in place and reports whether it changed anything.
func (s *scrubber) scrub(v any) bool {
	changed := false
	switch x := v.(type) {
	case map[string]any:
		if isLogEntry(x) {
			return s.entry(x)
		}
		set := func(idKey, nameKey string) {
			id, _ := x[idKey].(string)
			if !s.ids[id] {
				return
			}
			if cur, ok := x[nameKey]; ok && cur != s.name {
				x[nameKey] = s.name
				changed = true
			}
		}
		set("id", "name")
		set("seat", "seat_name")
		set("target_id", "target_name")
		set("source_id", "source_name")
		set("host", "host_name")
		set("attached_to", "attached_to_name")
		if id, _ := x["id"].(string); s.ids[id] {
			for _, k := range identityKeys {
				if _, ok := x[k]; ok {
					delete(x, k)
					changed = true
				}
			}
		}
		for k, c := range x {
			if skipKeys[plainKey(k)] {
				continue
			}
			switch c := c.(type) {
			case string:
				if now := s.value(x, k, c); now != c {
					x[k] = now
					changed = true
				}
			case []any:
				for i, e := range c {
					if text, ok := e.(string); ok {
						if now := s.value(x, k, text); now != text {
							c[i] = now
							changed = true
						}
					} else if s.scrub(e) {
						changed = true
					}
				}
			default:
				if s.scrub(c) {
					changed = true
				}
			}
		}
	case []any:
		for _, c := range x {
			if s.scrub(c) {
				changed = true
			}
		}
	}
	return changed
}

// isLogEntry tells a protocol.LogEvent by the fields every one has.
func isLogEntry(x map[string]any) bool {
	_, seat := x["seat"].(json.Number)
	_, kind := x["kind"].(string)
	_, text := x["text"].(string)
	return seat && kind && text
}

// entry scrubs one log entry.
func (s *scrubber) entry(x map[string]any) bool {
	text, _ := x["text"].(string)
	label, _ := x["label"].(string)
	choice, _ := x["choice"].(string)
	was := scrubbedEntry{text: text, label: label, choice: choice}
	votes, _ := x["votes"].([]any)
	for _, v := range votes {
		vote, _ := v.(string)
		was.votes = append(was.votes, vote)
	}
	// With no name known, the name can only be what a line about the seat
	// has in the place of one (scrubEntry).
	if len(s.names) > 0 && !s.holds(text) && !s.holds(label) && !s.holds(choice) && !slices.ContainsFunc(was.votes, s.holds) {
		return false
	}
	key := fmt.Sprint(x["seq"], x["kind"], x["seat"], x["target_seat"], x["seats"]) +
		strings.Join(append([]string{"", text, label, choice}, was.votes...), "\x00")
	now, ok := s.done[key]
	if !ok {
		now = s.scrubEntry(x, was)
		s.done[key] = now
		if now.text == lineNotShown && text != lineNotShown {
			s.notShown++
		}
	}
	changed := false
	put := func(k, before, after string) {
		if before != after {
			x[k] = after
			changed = true
		}
	}
	put("text", was.text, now.text)
	put("label", was.label, now.label)
	put("choice", was.choice, now.choice)
	for i := range votes {
		if was.votes[i] != now.votes[i] {
			votes[i] = now.votes[i]
			changed = true
		}
	}
	return changed
}

func (s *scrubber) scrubEntry(x map[string]any, was scrubbedEntry) scrubbedEntry {
	now := scrubbedEntry{text: lineNotShown, label: s.sentence(was.label), choice: s.sentence(was.choice)}
	for _, v := range was.votes {
		now.votes = append(now.votes, s.sentence(v))
	}
	var before protocol.LogEvent
	raw, err := json.Marshal(x)
	if err == nil {
		err = json.Unmarshal(raw, &before)
	}
	if err != nil {
		return now
	}

	seats := make([]protocol.SeatNames, len(s.seats))
	for i, seat := range s.seats {
		seats[i] = protocol.SeatNames{Was: []string{seat.name}, Now: seat.name}
		if seat.gone {
			seats[i] = protocol.SeatNames{Was: append(slices.Clone(s.names), s.name), Now: s.name}
		}
	}
	after := before
	after.Label, after.Choice, after.Votes = now.label, now.choice, now.votes
	if text, ok := protocol.RenameSeatsInLogText(before, after, seats, s.onlyCards); ok {
		now.text = text
		return now
	}

	// Not a line this version writes: an older server's words.
	if len(s.names) == 0 {
		if !s.aboutGone(before) || strings.Contains(was.text, s.name) {
			now.text = was.text
		}
		return now
	}
	if s.onlyCards(was.text, 0, len(was.text)) {
		now.text = was.text
		return now
	}
	if s.isGone(before.Seat) {
		for _, n := range s.names {
			if rest, ok := strings.CutPrefix(was.text, n); ok && findName(was.text, n, 0) == 0 && s.onlyCards(rest, 0, len(rest)) {
				now.text = s.name + rest
				return now
			}
		}
	}
	return now
}

// onlyCards reports whether every one of the names in text[from:to] is a
// card's.
func (s *scrubber) onlyCards(text string, from, to int) bool {
	for _, n := range s.names {
		for at := findName(text, n, 0); at >= 0 && at < to; at = findName(text, n, at+1) {
			end := at + len(n)
			if end <= from || s.partOfAnother(text, at, end) || s.cards[n] {
				continue
			}
			return false
		}
	}
	return true
}

func (s *scrubber) isGone(seat int) bool {
	return seat >= 0 && seat < len(s.seats) && s.seats[seat].gone
}

func (s *scrubber) aboutGone(e protocol.LogEvent) bool {
	return s.isGone(e.Seat) || e.TargetSeat != nil && s.isGone(*e.TargetSeat) || slices.ContainsFunc(e.Seats, s.isGone)
}

// line decodes one JSON document, scrubs it and encodes it again.
// A document that does not change is returned byte for byte, so a file
// with nothing to scrub is not rewritten at all.
func (s *scrubber) line(line []byte) ([]byte, bool, error) {
	dec := json.NewDecoder(bytes.NewReader(line))
	dec.UseNumber() // keep 64-bit ids and counters exact
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, false, err
	}
	s.learn(v)
	if !s.scrub(v) {
		return line, false, nil
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, false, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), true, nil
}

// lines copies src to w, scrubbing each line, and reports whether any
// line changed. A line that is not JSON is an error, unless dropBad says to
// leave it out.
func (s *scrubber) lines(w io.Writer, src io.Reader, dropBad bool) (bool, error) {
	r := bufio.NewReaderSize(src, 1<<20)
	rewrote := false
	for {
		line, rerr := r.ReadBytes('\n')
		hadNL := bytes.HasSuffix(line, []byte("\n"))
		body := bytes.TrimRight(line, "\r\n")
		if len(bytes.TrimSpace(body)) > 0 {
			out, changed, serr := s.line(body)
			switch {
			case serr == nil:
				rewrote = rewrote || changed
				body = out
			case dropBad:
				rewrote = true
				body, hadNL = nil, false
			default:
				return false, serr
			}
		}
		if hadNL {
			body = append(body[:len(body):len(body)], '\n')
		}
		if _, werr := w.Write(body); werr != nil {
			return false, werr
		}
		if errors.Is(rerr, io.EOF) {
			return rewrote, nil
		}
		if rerr != nil {
			return false, rerr
		}
	}
}

// file rewrites one file line by line, atomically, and does nothing if
// the file is absent or no line changes. A line that is not JSON is an
// error, and the file is left as it was, unless dropBad.
func (s *scrubber) file(path string, dropBad bool) error {
	err := replayfile.Rewrite(path, func(w io.Writer, r io.Reader) (bool, error) {
		changed, err := s.lines(w, r, dropBad)
		if changed && err == nil {
			s.files++
		}
		return changed, err
	})
	if err != nil {
		return fmt.Errorf("scrub %s: %w", filepath.Join(filepath.Base(filepath.Dir(path)), filepath.Base(path)), err)
	}
	return nil
}

// gameFiles are a game's files in the order they are scrubbed: the replay
// first, for the names only it still has.
func gameFiles(dir string, gameID uuid.UUID) (replay string, rest []string) {
	return replayPath(dir, gameID), []string{snapshotPath(dir, gameID), restorePointPath(dir, gameID)}
}

// ScrubPlayerFiles removes the identity of the given players from a
// game's files on disk (the crash dump, the replay and the restore
// point) and replaces their name with name. former is any name of theirs
// the caller knows, in case the files no longer say. A file that does not
// exist is fine; the first real error is returned after every file has
// been tried. With no data directory it does nothing.
//
// A resident room is locked while its files are rewritten, so a commit
// cannot append to the replay in the middle of it. The caller scrubs
// the live game first (Game.AnonymisePlayer through ApplyExternal) so
// the lines that commit writes have an anonymous seat. The engine's own
// events still hold what was written into them while the game ran, so
// the room scrubs whatever it writes from here on (Room.scrub).
func (m *RoomManager) ScrubPlayerFiles(gameID uuid.UUID, players []uuid.UUID, name string, former ...string) error {
	dir := m.DumpDir()
	if dir == "" || len(players) == 0 {
		return nil
	}
	s := newScrubber(players, name, former...)
	if room := m.Get(gameID); room != nil {
		room.mu.Lock()
		defer room.mu.Unlock()
		// A second deletion at the same table must not undo the first.
		if old := room.scrub; old != nil {
			for id := range old.ids {
				s.ids[id] = true
			}
			for _, n := range old.names {
				s.addName(n)
			}
		}
		room.scrub = s
	}
	m.replayMu.Lock()
	defer m.replayMu.Unlock()
	replay, rest := gameFiles(dir, gameID)
	// An append cut short leaves a line that is not JSON (#7663). Nothing can
	// read it, and it may hold the name, so it goes rather than keep the
	// whole replay unscrubbed.
	first := s.file(replay, true)
	for _, path := range rest {
		if err := s.file(path, false); err != nil && first == nil {
			first = err
		}
	}
	return first
}
