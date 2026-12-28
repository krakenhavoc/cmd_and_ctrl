# The pump's chance reads the tricks a seat has shown (#9545, S75)

`Config.AttackTrickSeen` (`heuristic/attack_trick_seen.go`), the follow-up to
#9451's `Config.AttackTrickRisk`, a look-ahead piece (#8362, ADR 0247 §3).
**AttackTrickRisk still ships off.** `heuristic-with:AttackTrickRisk` now seats
it with the new chance.

## Why the flat guess lost

#9451 charged an attack `AttackTrickShare` (0.25) of what a pumped block adds,
for every defender with a card in hand, mana open and an open source of a pump
colour that its commanders allow. Over 288 curated games it went 139 / 286 (Elo
−10).

The guess was far too high for these decks. A throwaway count (not committed)
read `game.CardPurposeOf` and `game.ModeSpecFor` for every card of the 44 arena
decks (12 curated, 8 wide, 24 precon). It found 7 instants whose purpose, or one
of whose modes, pumps or protects a creature until end of turn, in 4,400 cards:

| deck | tricks |
|---|---|
| boros-voltron | Boros Charm, Akroma's Will |
| simic-ramp, gruul-counters, selesnya-tokens | Return of the Wildspeaker |
| lcc-veloci-ramp-tor | Courageous Resolve |
| m3c-eldrazi-incursion | Eldritch Immunity |

That is 0.16% a card. A seven-card hand holds one about 1% of the time, not
25%. The counterspell guess it was modelled on is sound by the same count: the
22 decks with blue hold 60 instant counters, 2.7% a card, against
`counterCardShare`'s 3%.

## The change

With `AttackTrickSeen` (on in `DefaultConfig`, so it rides with
`AttackTrickRisk`), the chance is per seat and per card in hand, as
`counterChance` prices a counter:

    q      = AttackTrickCardShare (0.01) + AttackTrickSeenShare (0.08) · min(seen, AttackTrickSeenMax (3))
    chance = 1 − (1 − q)^hand

`seen` is the tricks the seat has shown this game, by the same purpose test:

- read from every graveyard (by owner), so a cast trick counts once it resolves
  or is countered, and a milled or discarded one counts too, since either shows
  what the deck holds;
- read from the stack (by caster), because a modal spell like Boros Charm
  declares its modes only there;
- kept in a per-game memo (`Policy.trickSeen`, reset with the game). An
  instance id is the same card from the stack to the graveyard, so a trick
  counts once, and it stays counted after the card leaves the graveyard.

With nothing seen, a seat with three cards gets 3.0% and one with seven 6.8%.
After two tricks seen, it is 46% and 77%. `mayHoldPump`'s gates are unchanged:
a card in hand, mana open, and an open source of a pump colour.

Fair play (ADR 0247 §3): graveyards and the stack are public. Nothing reads a
hand or a library.

| test (`attack_trick_seen_internal_test.go`) | result |
|---|---|
| `TestAttackTrickShareReadsTricksSeen` | the chance for 0 to 5 seen and hands of 0, 3 and 7, with the cap at 3 |
| `TestAttackTrickSeenPricesTheShownPump` | Courser into Bears: two Giant Growths in the defender's graveyard price the attack lower than none, and none prices it lower than off; the flat share is the harshest |
| `TestAttackTrickSeenCountsTricksOnly` | an instant pump, protection grant or team pump counts; a sorcery pump, a burn spell or a creature does not; the bot's own trick is not the defender's |
| `TestAttackTrickSeenMemo` | counted once over many decisions, kept after the graveyard is exiled, reset by a new game |
| `TestAttackTrickSeenReadsTheStack` | Boros Charm counts on the stack for its caster, and once more in the graveyard does not count again |
| `TestAttackTrickSeenReadsNoHiddenCard` | a Giant Growth in the defender's hand or library is not seen |

The #9451 tests still pass. They use the defaults, so they now run with the new
chance.

## Head to head

`boteval strength --current heuristic-with:AttackTrickRisk --baseline
heuristic --seed 1000 --no-suite --no-tally`. Both sides use develop
`9ba6824bd` plus #9451 and this change; the only difference is the switch. Each
deal is played in both seatings.

| tables | games | on | off | draws | share | 95% CI | Elo | same policy won both seatings (on / off) | split |
|---|---:|---:|---:|---:|---:|---|---:|---|---:|
| curated, 48 deals | 288 | 142 | 144 | 2 | 49.7% | 43.9–55.4 | −2 (−43 to +38) | 1 / 2 | 140 |
| precon, 5 of the 6 tables, 16 deals | 160 | 80 | 80 | 0 | 50.0% | 42.3–57.7 | +0 (−54 to +54) | 1 / 1 | 78 |
| wide, 32 deals | 128 | 62 | 65 | 1 | 48.8% | 40.3–57.4 | −8 (−68 to +52) | 2 / 3 | 58 |

For comparison, #9451's flat 25% on the same curated deals: 139 / 286, Elo −10,
2 / 6, 135 split.

The precon row leaves out the Duskmourn table (`dsc-*`). The first full precon
run died at game 134 of 192, on that table at seed 1002, when Old Stickfingers
in `dsc-death-toll`'s graveyard overflowed the stack. That is already filed as
#9584 and #9603. The run was redone with the other five tables passed as
explicit lineups. Both tables that hold a trick (lcc's Courageous Resolve, m3c's
Eldritch Immunity) are in it.

How often a trick is seen: an instrumented early build (not committed, reading
graveyards only, before the stack and modes were added) logged every new trick
and every chance read. In 24 curated games and 24 precon games (seeds
1000–1003 and 1000–1001), no seat showed a trick, and all 5,941 reads were at
the base share. The arena
decks give the chance almost nothing to read. Where a deck does run tricks, the
count does what it should, as the unit tests show.

## Against the pin and the suite

AttackTrickRisk ships off, and AttackTrickSeen does nothing without it
(`noteTricks` returns at once), so the shipped heuristic plays exactly as before
this change. The strength suite is 2776 of 2965 with the switch on
(`--current heuristic-with:AttackTrickRisk`) and with it off (`--current
heuristic`), with 0 new misses in every area, including `judged` (2366 of 2555).
It is the same with and without the switch, as it was with #9451's flat share.

## Verdict

**AttackTrickRisk stays off.** The second try (this chance) is neutral on all
three table sets: Elo −2, +0 and −8, with both seatings won by the same policy
in 1 / 2, 1 / 1 and 2 / 3 deals. The first try (#9451's flat 25%) was Elo −10,
with 2 / 6. The new chance removes most of the first try's lean: 140 of 144
curated deals split, against 135. But there is no gain to ship it on, because
these decks almost never show a trick. That meets #9545's second exit: two
tries measured neutral and written up. `heuristic-with:AttackTrickRisk` seats
it for a deck pool that runs tricks.

The same count puts the block side's flat `BlockTrickShare` (0.25, on in
`DefaultConfig`, with no colour gate) under the same doubt. That, and a buff
Aura cast into open removal mana, is #9626.
