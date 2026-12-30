# #9296: an edict keeps the death payoff beside its fodder (bot262, bot345, S75)

Built by bot262 on `feat/bot-r11-bot262-2`, stacked on #9261 and #9118's
branches. That branch was RETURNED (its #9118 commit's test went stale), and
#9118 closed without its switch. bot345 rebuilt it on `feat/bot-r11-bot345-1`,
one fix commit on develop `333636bd1` (roll-up 172): `edictOutletKeep`
(#9261) is on develop, and the charge needs nothing from #9118. Heuristic
only: no engine, wire, snapshot, catalog or closure-field change.

## What changed

`Config.EdictKeepsDeathPayoff` (`edict_payoff_keep.go`). An edict's pick
(`choices.go`: the `sacrifice_choice` kind and the `choose_cards` sacrifice
prompt) priced a death payoff at its body, `sacrificeLoss`, and credited the
payoffs the death fires now (`sacrificePickPayoffs`, #7241). What a payoff
given up would still drain for wasn't in its price. Now a picked permanent
with `death_payoff` rows costs:

> DeathPayoff × its rows × each death's triggers (1, plus the Teysa
> Karlovs that stay) × min(fodder − 1, outletFodderCap)

Fodder is every creature that stays when a sacrifice outlet stays, and
only the tokens when none does: they are what chump blocks, clamps and the
next edict take. The "− 1" is the edict's other pick, whose death now the
#7241 credit already counts. Without it, a board of Blood Artist, Teysa,
Orzhov Scion and Spawning Pit gave up Teysa over the Artist (seed
26296105, turn 5), charging the Artist for the one death the other pick
was credited with.

## The windows

I played 16 four-seat games with `heuristic-without:EdictKeepsDeathPayoff`
in every chair (`--lockstep --block-grace 0 --turn-budget 40 --oracle-text`,
decision log `all`) on T3 `dsc-death-toll, orzhov-aristocrats,
mono-black-aristocrats, blc-peace-offering` (seeds 26296300–307) and T1
`mono-black-aristocrats, orzhov-aristocrats, mardu-vampires,
lcc-blood-rites` (26296100–107). That's 105 edict windows of the bot's own
with a `death_payoff` permanent on board. With the switch on, 2 change:

| window | off | on |
|---|---|---|
| 26296306, turn 9, seat 1: Teysa Karlov, Morbid Opportunist, Blood Artist, Mirkwood Bats, three Spawn tokens, Spawning Pit | Morbid Opportunist (−2.25 against a Spawn's −2.70) | a Spawn (Opportunist −5.85). **The judged position `judged-f30843b4-1816-s1`** |
| 26296304, turn 10, seat 1: Teysa Karlov, Nadier's Nightblade, Woe Strider (the outlet), no token | Nightblade (−3.45 against −3.55) | Woe Strider, which escapes back. Not added to the suite: Nightblade's trigger is token-only, which the wire can't say (filed #9480) |

bot260's window (seed 2600301 round 5, Nightblade beside two Spirits under
Teysa) doesn't replay on this base: the game diverges before round 5. Its
board shape is in `edict_payoff_keep_test.go`. On develop `333636bd1` that
board already gives up a Spirit with the switch off, so
`TestAnEdictKeepsNightbladeBesideItsSpirits9296` is a regression pin. The
window that still needs the switch is the logged Morbid Opportunist one.

## Measurement

bot262's figures, on its stacked base (develop `dd6474db5`):

| run | result |
|---|---|
| head to head, `heuristic` against `heuristic-without:EdictKeepsDeathPayoff`, two chairs each, both seatings, rotated, lockstep, `--oracle-text --block-grace 0`, turn budget 40, on T3 (seeds 26296500–515) and T1 (26296600–615) | **32 / 64, 50.0% (Wilson 38.1–61.9%)**. Pairs 0 / 0 / 32 split, and all 32 deals play out the same in both seatings. 0 stalls |
| `boteval strength --tables curated --seeds 4` against pin `7f9090ce8b6f`, branch and `--current heuristic-without:EdictKeepsDeathPayoff` | 14 / 24 both (58.3%, 38.8–75.5%, Elo +58), pairs 3 / 1 / 8 split on both |
| strength suite | 2772 / 2963, judged 2366 / 2557, 0 new misses. The new position fails with the switch off (`TestAnEdictKeepsTheDeathPayoffBesideItsFodder9296`) |

bot345's, on develop `333636bd1`, with fresh seeds:

| run | result |
|---|---|
| head to head, `heuristic` against `heuristic-without:EdictKeepsDeathPayoff`, two chairs each, both seatings (two runs with the chairs swapped, `--rotate`, the same seeds), lockstep, `--oracle-text --block-grace 0`, turn budget 40, on T3 (seeds 34529600–615) and T1 (34529700–715) | **32 / 64, 50.0% (Wilson 38.1–61.9%)**. Pairs 0 / 0 / 32 split: every deal had the same winning deck on the same turn in both seatings. 0 stalls |
| `boteval strength --tables curated --seeds 4` against pin `7f9090ce8b6f`, branch and `--current heuristic-without:EdictKeepsDeathPayoff` | 16 / 24 both (66.7%, 46.7–82.0%, Elo +120), pairs 4 / 0 / 8 split on both |
| strength suite | **2844 / 3031 on, 0 new misses**; judged 2419 / 2606. Off: 2843, its one new miss being `judged-f30843b4-1816-s1` |

The event is rare: 2 changed windows in 105, neither in the head to
head's games. It's kept under the second rule, as a clearly wrong pick
removed with no regression.
