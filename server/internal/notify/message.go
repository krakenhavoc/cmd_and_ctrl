package notify

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

// message.go is ADR 0162 §3: plain text, one line and a link, nothing
// from the game's hidden information. The table name has already passed
// the ADR 0075 §2.6 filter; it is flattened here so it cannot restyle or
// restructure the message, and SendDM's empty allowed_mentions means it
// cannot ping anyone either.

// maxNameLen caps the table name in a message, as the invite DM does.
const maxNameLen = 80

// turnMessage is "your turn". Before turn 1 (the opening roll and the
// mulligans) there is no turn number to give.
func turnMessage(table string, turn int, link string) string {
	if turn <= 0 {
		return fmt.Sprintf("The game at **%s** is waiting on you. %s", flatten(table), link)
	}
	return fmt.Sprintf("It's your turn at **%s** (turn %d). %s", flatten(table), turn, link)
}

// filledMessage is "table ready" or "table filled" for a fill.
func filledMessage(table, link string) string {
	return fmt.Sprintf("**%s** is full and ready to start. %s", flatten(table), link)
}

// startedMessage is "table ready" for a start.
func startedMessage(table, link string) string {
	return fmt.Sprintf("**%s** has started. %s", flatten(table), link)
}

// idleWarningMessage is ADR 0211 §6's warning before a started game is
// closed for having had no move. The closing time is a Discord
// timestamp, which each reader sees in their own time zone, with how
// long is left beside it.
func idleWarningMessage(table string, closesAt time.Time, hours int, link string) string {
	at := closesAt.Unix()
	return fmt.Sprintf("**%s** will be closed on <t:%d:F> (<t:%d:R>) because no one has moved for %d hours. %s",
		flatten(table), at, at, hours, link)
}

// socialMessage is a "Friend requests and invites" DM (ADR 0213 §8).
// The link is the friends page, where the request, invite or ask is
// answered.
func socialMessage(kind Social, from, table, link string) string {
	who, at := flatten(from), flatten(table)
	switch kind {
	case SocialInviteSeat:
		return fmt.Sprintf("**%s** invited you to a seat at **%s** on CMD & CTRL. %s", who, at, link)
	case SocialInviteWatch:
		return fmt.Sprintf("**%s** invited you to watch **%s** on CMD & CTRL. %s", who, at, link)
	case SocialAskJoin:
		return fmt.Sprintf("**%s** asked to join you at **%s** on CMD & CTRL. %s", who, at, link)
	case SocialAskWatch:
		return fmt.Sprintf("**%s** asked to watch you at **%s** on CMD & CTRL. %s", who, at, link)
	case SocialSavedSeat:
		return fmt.Sprintf("**%s** saved you a seat at **%s**, a scheduled table on CMD & CTRL. %s", who, at, link)
	}
	return fmt.Sprintf("**%s** sent you a friend request on CMD & CTRL. %s", who, link)
}

// friendsURL is the client's friends page.
func friendsURL(base string) string {
	return strings.TrimRight(base, "/") + "/#/friends"
}

// gameURL is the client's route for a table.
func gameURL(base string, game uuid.UUID) string {
	return fmt.Sprintf("%s/#/games/%s", strings.TrimRight(base, "/"), game)
}

// flatten strips the characters a name could use to restructure or
// style the message, collapses whitespace, and caps the length.
func flatten(s string) string {
	s = strings.Map(func(r rune) rune {
		switch r {
		case '\n', '\r', '`', '*', '_', '~', '|', '>', '@', '[', ']':
			return ' '
		}
		if r < 0x20 {
			return ' '
		}
		return r
	}, s)
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) > maxNameLen {
		s = strings.TrimSpace(string([]rune(s)[:maxNameLen]))
	}
	if s == "" {
		return "your table"
	}
	return s
}
