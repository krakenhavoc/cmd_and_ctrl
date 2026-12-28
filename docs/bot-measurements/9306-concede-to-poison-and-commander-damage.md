# Conceding one hit from poison or commander damage (#9306, S75)

2026-12-28 UTC, develop `61f5669da` plus the branch. Switch:
`Config.ConcedeOtherClocks` (`heuristic/concede.go`, in `config_general.go`; off =
`heuristic-without:ConcedeOtherClocks`). On in `DefaultConfig`, off in
`BaselineConfig`.

The concede rule read only life. With the switch on it also holds, at any life
total, when one creature an opponent controls loses the bot the game with its next
unblocked hit, by poison or by commander damage. No hand, no creatures and three
turns running still apply. At a healthy life total the bot must also have nothing
but lands and mana artifacts, no commander within a mana of a cast, no spell or
ability on offer, no teammate who would lose with it, and have had a turn of its own
past the draw.

Card data: a partial dump (one printing of each arena deck's card, its tokens and
the basics, from Scryfall's collection API), so these games may not replay move for
move on a full one.

## Games

| run | result |
|---|---|
| `strength --no-games`, switch on and off | 2772 / 2963 both |
| on against off, `boros-voltron`, `mono-green-stompy`, `blc-squirreled-away`, `atraxa-superfriends`, seeds 9306000–9306023, 48 games | 24 / 48, 50.0% (95% CI 36.4%–63.6%) |
| on against off, `boros-voltron` twice, `mono-white-weenie`, `wubrg-dragons`, same seeds, 48 games | 24 / 48, 50.0% (36.4%–63.6%) |
| both | 48 / 96, 50.0% (40.2%–59.8%) |

**The new part never fired**, so the even score is not evidence about strength: in
all 48 deals the same chair won in both seatings. The binary carried extra log
lines, not committed, that counted what the rule saw on both sides:

| in the 96 games | count |
|---|---:|
| turns on which a bot was one hit from losing this way (each bot counted) | 468 |
| bots that were, at some time | 150 |
| games with one | 84 |
| of those turns, with no hand and no creatures | 0 |
| concessions, for any reason | 0 |

The count includes the turns on which the hit was already on its way. So the clock is
common at a table with a Voltron deck, and the empty hand and board beside it are
what is rare. A further 8 games with the switch on everywhere (seeds 9306000–9306003,
the second table) checked the log itself: the threats it named in the lines read were
commanders, with a total and a power that reach 21.

## What this doesn't show

- Whether conceding there is right, or how long it saves a table. No game got there;
  unit tests and two games through the real runner cover it.
- Poison. The dump's only toxic or infect cards are Bloodroot Apothecary and Phyrexian
  Hydra. No arena deck is built on poison.
- "Players can't get counters" (Solemnity, Suncleanser) is not on the wire as a fact
  about the player. A bot under an opponent's Solemnity with nothing left could
  concede to poison it can't be given.
