package main

import (
	"fmt"

	"gophercises.local/deck/deck"
)

func main() {
	cards := deck.New(
		deck.Filter(func(card deck.Card) bool {
			return card.Suit != deck.Spade
		}),
		deck.Sort(func(cards []deck.Card) func(i int, j int) bool {
			return func(i, j int) bool {
				return cards[i].Rank > cards[j].Rank
			}
		}),
		deck.Shuffle(),
		deck.Multiply(2),
	)
	for _, val := range cards {
		fmt.Println(val)
	}
}
