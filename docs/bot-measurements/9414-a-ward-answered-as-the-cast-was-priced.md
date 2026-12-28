# A ward is answered as the cast was priced (#9414, S75)

2026-12-28 UTC, develop plus PR #9393 (`7eb4a4be8c`) and the branch. Switches, both
in `heuristic/ward_agrees.go` and `config_saves.go`, on in `DefaultConfig`, off in
`BaselineConfig` and with `heuristic-without:<Switch>`:

- `WardPaysForHarm`: a ward on the bot's own Aura, or on the enters trigger of a
  permanent that declares `enters_destroys` or `enters_removes_creature`, is priced
  by what the pick is worth, as `WardPaysForRemoval` (#7830) prices a declared
  removal spell. An Aura that declares `benefit` is left out.
- `CastReadsWardAnswer`: a cast at a permanent whose ward asks for life the bot
  would then decline to pay is not made.

Neither pays the bot's last life. An Aura that declares nothing is priced as
answering its host both when cast and at the ward, so a weak one is overpriced in
both places alike. Only casts are held back: an activation or a trigger's pick at a
ward whose life the bot won't pay is chosen as before.

## The issue's window

Seed 9400001, turn 9: 6 life, Kenrith's Transformation at Valgavoth, Harrower of
Souls (ward, pay 2 life). Both windows are in `heuristic/testdata/`.

| | the cast | the ward |
|---|---|---|
| switches off | made (+13.50) | declined, the Aura is countered |
| switches on | made (+13.50) | paid, the bot goes to 4 |

Replayed with the switches on, the game does the same. A unit test asks both
questions at eight life totals from 2 to 40, for an Aura, a removal spell and a
bounce: the cast is made exactly when the ward would be paid.

## Suite

2773 of 2964 on the base, with these and #9415's switch on, and with all three off,
with the same misses.

## Games

`boteval strength`, `RefuseFatalEntries` (#9415), `WardPaysForHarm` and
`CastReadsWardAnswer` on against all three off, lockstep, both seatings, turn budget
60, seeds 9414000–9414003, 9414010–9414013 and 9414020–9414023:

| table | games | on | off | draws |
|---|---:|---:|---:|---:|
| blc-animated-army, otc-grand-larceny, dsc-endless-punishment, blc-peace-offering | 24 | 12 | 12 | 0 |
| dsc-endless-punishment, dsc-death-toll, dsc-jump-scare, dsc-miracle-worker | 24 | 12 | 12 | 0 |
| all | 48 | 24 | 24 | 0 |

24 of 48, 50.0% (Wilson 95% 36.4–63.6). All 24 deals split. Both tables hold
dsc-endless-punishment, the deck with Blood Seeker and Valgavoth. The rules fire
rarely, so the games only check for a regression. They show no gain and can't rule
out a small loss. How often each rule fired was not counted. The Scryfall dump held
only the cards of the built-in decks.
