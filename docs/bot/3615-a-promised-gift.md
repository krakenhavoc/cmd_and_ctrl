# A promised gift (#3615, S75)

A gift card (CR 702.174, ADR 0089) is offered once unpromised and once
per opponent who could receive the gift. `Config.PriceGifts`
(`gift_price.go`) charges a promised cast what the gift gives its
recipient, through `giftsValue`, the price `tax.go` puts on what an
opponent's tax gives them. The printed keyword decides the amount:

- a card is a draw (`Hand`);
- Food and a Treasure are a token (`TokenWeight`);
- a Fish or an Octopus is a creature of its size;
- an extra turn is a turn (`Turn`).

`ScoreEval` weighs the strongest opponent twice, so a gift to the leader
costs most, and the threat model breaks ties towards the weakest seat.
Before it, a gift was free: the bot promised every gift whose promised
cast scored no worse (Wear Down's second target), and gave it to the
first opponent listed, whoever was winning. `heuristic-nogiftprice`
turns it off in the arena; `BaselineConfig` leaves it off.
