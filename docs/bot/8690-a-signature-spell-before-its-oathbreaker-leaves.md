# A signature spell before its Oathbreaker leaves (#8690)

**`Config.SignatureBeforeOathbreakerExit`** (`aiseat/heuristic/oathbreaker_guard.go`;
without it: `heuristic-without:SignatureBeforeOathbreakerExit`).

At an Oathbreaker table ([ADR 0249](../decisions/0249-oathbreaker.md)
rule 7, official rule 906.11), the signature spell can be cast only while its
Oathbreaker is on the battlefield. A planeswalker with no loyalty is put into
its owner's graveyard (CR 704.5i), and an Oathbreaker goes to the command zone
instead (rule 906.10). The bot priced a loyalty activation on its own. So a
minus that took its Oathbreaker to 0 could lock the signature spell, even when
the spell was castable in that same window and the bot was holding it for an
opponent's turn. Seed 85631, round 7: Rowan Kenrith on 2 used his −2 (+4.58).
The bot was holding Lightning Bolt for an opponent's turn, though it could have
cast it from the command zone at a creature (+7.20). Rowan went home, and the
Bolt was locked with him.

Now, when the decision is such an activation and the window offers a cast of
the bot's own signature spell from the command zone that clears the window's
bar, the best such cast is made first. The activation is offered again in the
next window, with the spell back in the command zone at its new tax. The bot
casts it first again only while that cast still clears the bar.

The rewrite is skipped in two cases:

- **A turn plan.** The decision is part of one, so its mana and order are
  already planned.
- **A partner that covers the spell.** The bot keeps another Oathbreaker
  whose colours cover the spell's, so the spell may stay castable. Partners
  pair by colour identity (ADR 0249 §8), and the wire doesn't carry the
  pairing.

Away from an Oathbreaker table no card is a signature spell, so nothing
changes.

The games are in
[8690-a-signature-spell-before-its-oathbreaker-leaves.md](../bot-measurements/8690-a-signature-spell-before-its-oathbreaker-leaves.md).
