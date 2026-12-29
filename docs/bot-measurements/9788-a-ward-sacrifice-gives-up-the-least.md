# A ward's sacrifice gives up the least (#9788, S75)

2026-12-28 UTC, develop `b0e0ebc8f`. This is an engine declaration, not a switch:
`effects/ward.go`'s sacrifice pick now declares `Destination: game.ChooseSacrifice`.

Before this, a "ward—sacrifice a permanent" pick declared no destination. The
heuristic gave every candidate the flat `0.5 "choose cards"`, and the enumerator's
order decided. Declared, the pick is priced like an edict's (`edictPickLoss`,
`Config.PriceEdictPicks`), so the bot gives up the least. The client already labels
a `sacrifice` destination as a sacrifice, so players see that too.

## The issue's window

judged121, `mkc-revenant-recon, m3c-creative-energy, blc-animated-army,
m3c-eldrazi-incursion`, seed 12110300, round 8. The window is
`heuristic/testdata/9788-ward-under-dreadsire.json.gz`. Copies of Eldrazi Confluence
target Ulamog's Dreadsire, whose ward asks for "a permanent with mana value 1 or
greater".

| pick | Satya (commander) | Conversion Apparatus | Arcane Signet | chosen |
|---|---:|---:|---:|---|
| undeclared (develop) | 0.50 | 0.50 | 0.50 | Satya |
| declared (branch) | −11.15 | −3.76 | −1.76 | Arcane Signet |

## Games

The judged table replayed on the branch, seeds 12110300–12110307, `--rotate
--lockstep`, against develop's logged games on the same seeds. Every ward payment:

| | develop | branch |
|---|---|---|
| ward sacrifices | 11 | 11 |
| commanders among them | 2 (Satya first of 3 left, Bello first of 4) | 1 (Satya, the last permanent s1 had left) |
| seed 12110301, round 12 | Blaster Hulk, over Talisman of Conviction | Talisman of Conviction |

On the branch, Satya goes only when she is s1's last permanent that can pay. The bot
still pays every ward it is asked for, here eleven times across three seats. That
flat confirm (accept 1.0 against decline 0.5) is #9827.

## Strength

`boteval strength --tables curated --seeds 4` against the pin `7f9090ce8b6f`: develop
and the branch play the same 24 games, 14 / 24, 58.3% (38.8–75.5%), Elo +58. Pairs:
3 won both seatings by current, 1 by the pin, 8 split. The suite is 2794 / 2983 on
both, with 0 new misses. The replay's 8 games, the strength run and the 3 games of a
16-game develop-table run I stopped (no ward fired in it) are in the games tally on
this branch.
