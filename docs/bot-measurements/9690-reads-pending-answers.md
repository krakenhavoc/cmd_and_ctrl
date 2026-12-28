# A bounced token and a teammate's Aura on the stack (#9690, S75)

2026-12-28 UTC, develop `63507cc23d`, #9449 and this change. Switch:
`Config.ReadsPendingAnswers` (`heuristic/pending_answers.go`), on in `DefaultConfig`, off in
`BaselineConfig`; off = `heuristic-without:ReadsPendingAnswers`.

- A **token** that a pending item returns to its owner's hand counts as removed, whichever
  seat's item it is, a chosen mode, a trigger or a spell. A nontoken permanent comes back and
  is not counted.
- A bounce or a flicker at the permanent a **teammate's** Aura spell targets is worth its
  price less the price of the permanent removed, which is what the bot pays for the Aura. It
  keeps its price at an attacker of a combat that kills the team.

A trigger's stack item now carries `mode_purposes`, the declared purpose of each chosen mode.
A triggered row does not list its modes, so nothing on the wire said that Hullbreaker
Horror's second mode, which has declared its bounce since #9701, was the one chosen.

## The issue's boards

`TestNoRemovalAtATokenATeammateIsReturning` and `TestNoBounceUnderATeammatesAura`, on the
engine at a Two-Headed Giant table:

| pending | the bot holds | switch off | switch on |
|---|---|---|---|
| Hullbreaker Horror's bounce at a token | Putrefy | at the token (7.56) | pass (0.60 at the token) |
| the same at a card | Putrefy | at the card (14.52) | the same |
| Darksteel Mutation at Oblivion Sower | Ephara's Dispersal | at the Sower (14.96) | pass (1.20 at the Sower) |

## Suite

`strength --no-games`: 2790 / 2979 before. After, 2793 / 2982: the three added positions pass
(one is #9449's) and every other line is the same. `pending-answer-d80fa0c6-1-s1` and
`pending-answer-02335684-1-s1` are the two boards above; the pinned bot misses both.

## Games

On against off, `boteval arena --two-headed-giant --rotate --lockstep --block-grace 0
--turn-budget 40`, teams a,a,b,b and then b,b,a,a on the same seeds. The null is 1/2.

| teams | seeds | with the switch |
|---|---|---|
| atraxa-superfriends + group-hug, golgari-reanimator + azorius-counters | 9690000–9690011 | 12 / 24, 50.0% (95% CI 31.4%–68.6%) |
| m3c-graveyard-overdrive + m3c-tricky-terrain, mkc-deep-clue-sea + dsc-miracle-worker | 9690100–9690111 | 12 / 24, 50.0% (95% CI 31.4%–68.6%) |
| both | | 24 / 48, 50.0% (95% CI 36.4%–63.6%) |

Every logged decision with something on the stack (17,830) was asked again with the switch
on and off. **No answer differed**, so each deal was played the same twice and split. These
games show only that the switch does nothing where it has nothing to read. No strength result
is claimed.

The issue's tables were then played with the switch off for every seat, seeds
12012400–12012403 and 12012200–12012207, and asked again the same way (5,094 decisions; one
game's last 104 were past the log's size cap):

- Seed 12012400, turn 8, the issue's window: off, Putrefy at the Frog Lizard token (5.79); on,
  it passes and holds Putrefy for an opponent's turn.
- Seed 12012206 no longer reaches its window on this develop. Only the engine test and the
  suite position show the Aura half.

## Not covered

- The wire has no size for an Aura's harm, so a teammate's Weakness keeps a bounce away as
  Pacifism does. An Aura that declares nothing (Darksteel Mutation) is read as harmful.
- Only a teammate's Aura is read, not the bot's own.
- Removal that is no bounce still goes at a permanent a teammate's Aura is about to
  neutralise.

The card dump is partial: the arena decks' cards, tokens and basics.
