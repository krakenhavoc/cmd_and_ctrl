# Turned-up counters, and marks that remove nothing (#7635, S75)

The two windows [the first pass](7635-early-mana-on-the-lesser-play.md) left or
that were added later. They have separate causes and separate switches.

| position | cause | before | after |
|---|---|---|---|
| `judged-ac717378-377-s2` (a pass over Hooded Hydra face down) | the face-down cast was priced as the printed 0/0; the five counters it turns up with were not on the wire | cast +0.87, Swords to Plowshares held at +3.32 | passes: cast +6.32, `Config.PriceTurnedUpCounters` |
| `judged-b62ff169-441-s2` (Bounty Board's counter over Charismatic Conqueror) | the counter's pick was priced as removal of Zinnia, Valley's Voice | counter +3.26, Conqueror +2.49 | passes: counter below the cast, `Config.PriceLastingMarks` |

Each frozen view predates the catalog fields, so the fields the catalog now sends
for that one card were added to it.

**Declared.** The counters are read off the catalog's own "as this is turned face
up" replacement, so nothing is declared twice: Hooded Hydra 5 and Bubble Smuggler
4. Crowd-Control Warden counts its number as it turns up and sends none. `lasting`
is declared on rows that only put a named counter on a creature: Bounty Board and
Bomb Squad (`harm`), Butch DeLoria, Navigator Rank, Daring Fiendbonder and Sensei
Golden-Tail (`benefit`). Bounty Hunter and Termination Facilitator are left out,
because their counter sets up a destroy, and so are shadow counters, which help
and hurt.

| measurement | seeds | games | result |
|---|---|---:|---|
| `heuristic-without:PriceTurnedUpCounters` | 1000–1023 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0, no stalls |
| `heuristic-without:PriceLastingMarks` | 1000–1023 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0, no stalls |
| strength suite | | 2751 positions | 2393, base 2391; no new miss |

Both head to heads used the one table whose decks hold the cards
(`mkc-deadly-disguise,dsc-jump-scare,mkc-deep-clue-sea,lcc-blood-rites`), lockstep,
rotation, turn budget 60. All 24 deals split in each. The two games of a deal
ended on different turns in 5 deals for the counters and in 2 for the marks, so
the switches do change some games, in few deals and with no measured gain or loss.

Each switch rests on one judged window. The Hydra's price does not read what the
judge named, Kaust, Eyes of the Glade turning it up for free: nothing on the wire
says a row does that. It passes because the bot's three lands and the lands in
hand reach the morph cost of five.
