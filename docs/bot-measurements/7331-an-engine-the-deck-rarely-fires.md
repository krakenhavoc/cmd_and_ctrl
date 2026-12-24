# An engine the deck rarely fires (#7331, S75)

The last window of the issue. Follows
[what a binned card is worth](7331-what-a-binned-card-is-worth.md), which left
it because nothing on the wire said that Ugin's Mastery needs a colorless
creature spell. Its row now declares that and the card it manifests
([ADR 0241](../decisions/0241-how-often-a-trigger-fires.md#amendment-2026-12-24-a-manifest-for-each-colorless-creature-spell)),
and `RareCastEngines`
([bot.md](../bot.md#pending-choice-answers-3615-s75)) prices such a permanent
in a surveil by how often the bot's own cards fire it.

| window | off | on |
|---|---|---|
| `judged-45586775-1547-s1` | Surveil 2: Arcane Signet to graveyard | Surveil 2: all to graveyard |

The two limits, ten nonland cards seen and under a fifth of them of the kind,
were set by judgement and not tuned. They keep an engine the deck is built for:
at two turns of firings Enchantress's Presence would look like a card to bin.

The position was captured before the row existed. Its Ugin's Mastery now carries
the rows the server sends today, and nothing else in it changed. On the strength
suite 2504 of 2766 positions pass, and no position is newly missed.

The new row reaches more than the surveil: any price of a cast engine reads it.
So a second check gave it to Ugin's Mastery in the bot's view of all the suite's
positions that show the card (80 of the 98 that name it have it in a zone the
view describes). One answer of the 98 changed, the window above, and only with
the switch on.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:RareCastEngines`; mkc-revenant-recon, mkc-deep-clue-sea, mkc-blame-game, mkc-deadly-disguise; both seatings, lockstep | 7331900–7331903 | 8 | 4 / 8; pairs 0 / 0 / 4 split |

**The games never reached the rule.** None of the 50 surveils in the decision
logs showed Ugin's Mastery, so they show only that nothing broke. The switch is
on for the suite position and the unit tests.

Not covered: a scry, whose options carry no rows; and a morph or disguise card
in the graveyard or already face up, which the view doesn't mark, so a morph
deck that shows none in hand and has nothing face down can still bin the card.
