# Weak activations (#7671, S75)

Six judged windows where the bot spent a permanent, a card or its last mana
on an activation worth less than what it gave up. Three switches, described
in [bot.md](../bot.md); each window below is pinned with its switch on and
off in `aiseat/heuristic`.

| window | what priced it wrong | rule |
|---|---|---|
| `judged-4e0f3401-2616-s0` Hall of Heliod's Generosity | the bot's own Redress Fate was on the stack, about to return the card it took | `ActivationWaitsForOwnStack` |
| `judged-59d8b5d2-1788-s3` Phyrexian Reclamation | taken with its own first activation unresolved | `ActivationWaitsForOwnStack` |
| `judged-5e4b7440-754-s1` Wolfwillow Haven | taken with Wizard Class's level 2 (two cards) unresolved | `ActivationWaitsForOwnStack` |
| `judged-66ef9675-857-s3` Food | eaten at the flat 0.50, though it was the only token Hazel could tap for mana | `LastManaTapKept` |
| `judged-6d22fb27-1708-s1` adapt over Cold-Eyed Selkie | the Selkie was priced at its 1/1 body (0.69), without the counter Hakbal's combat trigger puts on a Merfolk (2.14 with it, against 1.45) | `PriceCombatCounterCasts` |
| `judged-399f079e-532-s0` Watcher of Hours suspended over the Clue | nothing in the view says Morska's counters come on the second card drawn each turn | left, a known miss |

`judged-5beb7d33-1551-s3` (Lazav copying one card in response to copying
another) passes too, with the first switch.

**What the first switch does not fix.** It moves an activation later; it does
not reprice it. Replayed with the stack already resolved, the bot still
sacrifices Wolfwillow Haven (+1.99) and still pays for Phyrexian Reclamation
(+3.31 on the Snitch, against +2.67 for casting Umbral Collar Zealot). So
those two positions pass on waiting, and the waste their judge described can
come one window later. A mana source's price (1.00) would leave Haven above
the bar of 0.50. A card returned to hand is priced at its body on the
battlefield, and nothing in the view says Mirko's return happens at the end
step.

The suite is 2181 of 2637, against 2175 with the three switches off. No
position goes from pass to miss. One known miss,
`judged-854d4654-624-s1`, changes its wrong answer: with Merrow Reejerey
priced higher, the bot holds up Commit instead of casting it.

Head to head, `boteval strength --current heuristic`, lockstep, rotation,
0 stalls, decks from the `work/s82-cards` full dump (`all-cards.json.gz`) with
its 35 `reversible_card` printings flattened:

| without | tables | seeds | games | wins | share (95% CI) | Elo |
|---|---|---|---:|---:|---|---:|
| all three | precon (six) | 1000-1003 | 48 | 22 | 45.8% (32.6%-59.7%) | -29 (-126 to +68) |
| `PriceCombatCounterCasts` | the LCC table alone | 7671000-7671023 | 48 | 26 | 54.2% (40.3%-67.4%) | +29 (-68 to +126) |

Neither shows a difference, and 48 games can claim no strength either way.
The second run was added after the first, because the LCC table (Hakbal's
deck) went 2 of 8 there while the other five split 4 to 4. It is not a fresh
test of all three switches.

The second run first crashed in `feedsTheTable` (`hand_rock_next.go`, #7276):
it reads an activated row off a source that is not on the battlefield. The
code is not part of this change, and the crash is not fixed by it. The run
above is from a build with a nil check there, and is otherwise this tree.
