# Pending choices and politics, round 2 (#3615, S75)

A second pass over the pending-choice answers and the political choices
(votes, gifts, goad, "choose an opponent", "target opponent"). The
dump, the tables and the arena settings are the first pass's.

**What was left.** #6577's audit was re-run on develop `d143c7423`:
12 baseline games, seeds 1000–1003 on each table, all four seats on the
heuristic, decision logs in `all` mode. It grouped every choice window
with two or more answers by kind and by the reason the bot gave. Only
two windows still fell through to "unrecognised choice": Tireless
Provisioner's Food or Treasure, and the opponent who separates Fact or
Fiction's piles. Neither has a wrong answer worth a rule. Arcane
Bombardment's six "don't cast" windows were each a free Counterspell
whose only target was the bot's own spell, so declining was right.
Every strength-suite position in the choice and multiplayer areas
already passed (65/65 and 19/19), and #6567's two Sai edicts were
fixed by #6577 (pinned in #6581).

Two political choices have no rule at all, and neither comes up in the
curated decks, so the audit could not see them:

- **Gifts** (CR 702.174). Nothing priced the promise or its recipient.
- **"Choose a player / an opponent"**. Every seat scored the same.

**Gifts** (`Config.PriceGifts`, `gift_price.go`). A cast that promises
a gift is charged what the gift gives its recipient, through
`giftsValue`, the price of a card or token an opponent's tax gives
them. Before, a gift was free: Wear Down promised its gift whenever the
second target scored anything, and gave the card to the first opponent
listed, here the leader with three Dragons.

Head to head, `heuristic` against `heuristic-nogiftprice`, two seats
each, both seat orders on all three tables, seeds 2000–2023 (144
games): 72 / 72 of 288 seat-games, 25.0% (20.4–30.3) each. All 72
deal pairs mirrored exactly, the same number of turns with the winner
swapping with the seating, because no curated deck holds a gift card.
So the change costs nothing where it does not apply. The
`gift-weakest-wear-down-s0` position (a constructed four-seat board
with the real Wear Down and the real enumerator) passes, and the pinned
heuristic misses it. Strength suite on this branch: 219 of 241 today against 202 for the pin (218 without the new position).

**Choosing a player** (`Config.PricePlayerChoices`,
`choose_player.go`). `effects.ChoosePlayer` takes a `Purpose`, harm or
benefit, carried on the prompt as `control_purpose` (ADR 0102's field).
Twenty-one cards whose clause clearly harms or helps the chosen seat
declare one. The heuristic then picks:

- for a harm, the opponent the threat model reads as closest to
  winning, never itself;
- for a benefit, itself when the card offers it, otherwise the
  opponent furthest from winning.

Before, it took the enumerator's first seat, the one with the most
life. Head to head, `heuristic` against `heuristic-noplayerchoices`,
the same 144 games: 72 / 72 of 288 seat-games, 25.0% (20.4–30.3) each.
All 72 deal pairs mirrored, because no curated deck holds one of the
twenty-one cards. The `choose-player-harm-s0` and
`choose-player-benefit-s0` positions (the real engine prompt, the
enumerator and the seat's view) pass; the pinned heuristic misses
both.

The round-2 decision logs and reports stayed on the cloud machine.
