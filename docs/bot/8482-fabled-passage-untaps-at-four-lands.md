# Fabled Passage's land is mana once it is the fourth (#8482, S75)

`Config.FetchUntapAtLands` (`fetch_untap_at_lands.go`, in `config_lands.go` after
`FetchCountsItsLand`; off in `BaselineConfig` and as
`heuristic-without:FetchUntapAtLands`). It extends the fetch timing of
#7217 (`activation_wait.go`) and #6903 (`fetch_first.go`).

**What was wrong.** Fabled Passage reads "Then if you control four or more lands,
untap that land". With three other lands its basic comes in untapped, so it is an
untapped fetch. Its row declared `Lands: 1` and no `LandsUntapped`, because below
four lands the land stays tapped. Both main-phase fetch rules read only
`lands_untapped`. `fetchNeededNow` gave up on a fetch with none, so the Passage
always waited for the end step before the bot's turn. `untappedFetch` never
cracked it before a cast. In bot180's audit (seed 1800005, round 7, seat 3) the
bot had eight other lands tapped, a Treasure and the Passage untapped, and Night's
Whisper `{1}{B}` in hand. It held the Passage for a later window, so the Whisper
waited a turn.

**What it does now.** The row declares `LandsUntappedAtLands: 4`, on the wire
as `lands_untapped_at_lands`. It is a fact on the card, not a pattern read from
its text (#7519). With the switch on, the bot counts its lands after the fetch:
its lands now, less the Passage (sacrificed), plus the land it finds. If that is
at least 4, the found land counts as untapped. Then both rules see its mana this
turn:

- the Passage is cracked in the main phase when its land pays for a card in hand
  or the command zone that is not on offer;
- and it is cracked before a cast, so the next window counts its mana.

With two other lands the found land is only the third and stays tapped, so the
Passage still waits. What the fetch is worth is priced as before. Only its
timing changes.

Measured in
[`../bot-measurements/8482-fabled-passage-untaps-at-four-lands.md`](../bot-measurements/8482-fabled-passage-untaps-at-four-lands.md).
