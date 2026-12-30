# A mana grant priced in hand (#9899, S75)

Ring of Unity ("Artifacts you control have '{T}: Add {C}{C}.'") has no mana row of its
own, so in hand it read as a seven-mana artifact that makes nothing. In bot293's Nauctis
games every one of its 20 cast offers was priced +2.80 "cast permanent", with no other
artifact out and with three (seed 2930502, turn 13).

The server now says, on a card in its owner's own hand, what the card's grant would give
out once it resolved (`CardView.grants_mana`, [protocol.md](../protocol.md);
`game.GrantedManaIfEntered`): the row, whether the card itself carries it, and for each
permanent it would reach what one tap of it would then make over its own rows (2 on a
plain artifact, 1 on an Arcane Signet, 0 on a Sol Ring).

Under `Config.SacrificeReadsGrantedMana`, the switch for #9899's sacrifice half
(`granted_mana_cast.go`):

- The resolved card is priced as the rock that adds all of it when that beats its price
  as an artifact (`grantedManaBody`, read by `resolvedValueFor` in `fuel.go`). The Ring
  with a plain artifact and a Signet out is a five-mana rock: +3.80 against +2.30 in the
  unit position. A lone Ring, a {C}{C} rock, keeps its artifact price.
- `castMana`, what the cast itself makes a tap of, counts the card's own row only: the
  permanents it reaches were most likely tapped to pay for it.

`heuristic-without:SacrificeReadsGrantedMana` turns it off together with the sacrifice
half; `BaselineConfig` leaves it off.
[Measurement](../bot-measurements/9899-a-mana-grant-priced-in-hand.md).
