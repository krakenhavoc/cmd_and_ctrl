# Tenuous Truce goes where its cards help least (#9072, S75)

2026-12-27 UTC, develop `0158af3e8` plus #8951 and the branch. Switch:
`Config.PactPicksWeakestSeat` (`heuristic/pact_player.go`, in `config_choices.go`;
off = `heuristic-without:PactPicksWeakestSeat`). On in `DefaultConfig`, off in
`BaselineConfig`.

Tenuous Truce draws a card a round for its controller and for the player it
enchants. It declared only `Aura` harm, so its pick was priced as harm at that
player, with the leader premium. It now declares `EnchantedPlayerDraws`. The pick is
priced by the bot's own cards, less the enchanted seat's by its share of the
opponents' threat, times the lasting life share a Curse has.

Card data: a partial dump (one printing of each arena deck's card, its tokens and
the basics, from Scryfall's collection API), so these games may not replay move for
move on a full one.

## Where it goes

`arena --lockstep --rotate --pressure --block-grace 0`, 8 games a run, all four seats
with the switch on, then all four with it off, on the same seeds. Every Truce cast:

| seeds | switch off | switch on |
|---|---|---|
| 9072200–07 | 3 casts, all at the threat leader | 3 casts, none at the leader |
| 8030020–27 (#9050's lineup) | 2 casts: one at the leader, one at a seat on 8 beside a leader on 57 | 1 cast, not at the leader |

Three of those windows are the same in both runs, and in all three the pick moved off
the leader. The cast at the seat on 8 is #9050's bug (a declared Curse priced as
burn). A pact no longer takes that path, whether or not #9050's fix is in.

## Games

| run | result |
|---|---|
| `strength --no-games`, switch on and off | 2767 / 2958 both |
| on against off, Bloomburrow precon table, seeds 9072000–9072023, 48 games | 23 / 48, 47.9% (95% CI 34.5%–61.7%) |
| on against off, the two decks that hold Truce in all four chairs, seeds 9072100–9072123, 48 games | 27 / 48, 56.2% (42.3%–69.3%) |
| both | 50 / 96, 52.1% (42.2%–61.8%) |

**No strength difference shows**, and 96 games could show only a large one. 15 of the
48 deals ended differently (another winner or another turn): 5 at the first table,
10 at the second. In 6 deals one side won both seatings: 4 with the switch on, 2
with it off.

Only `blc-peace-offering` and `blc-family-matters` hold the card, and only Tenuous
Truce declares the field, so no other arena deck's games can change. The curated
tables were not run for that reason.

## Why it is kept

The price now says what the card does, and the games show no cost.
`heuristic/pact_player_test.go` holds the issue's board (a leader on 57, two seats
around 30), a seat about to die, the heads-up price, and that a true Curse's price
does not move.

## Not covered

- The bot still doesn't know that attacking the enchanted player, or being attacked
  by them, sacrifices the Aura. Nothing in the attack pricing reads an Aura on a
  player.
- An `aura_host` prompt (Truce put onto the battlefield without being cast) carries
  only the Aura's harm, so it is still answered as a Curse.
