package main

import (
	"fmt"

	"gophercises.local/blackjack"
	"gophercises.local/deck"
)

type AI struct{}

func (ai AI) Play(cards blackjack.Cards, dealer deck.Card) blackjack.Move {
	score := blackjack.CardsScore(cards)
	switch {
	case score >= 17:
		return blackjack.MoveStand
	case score >= 13 && dealer.Rank <= 7:
		return blackjack.MoveStand
	case score == 12 && dealer.Rank >= 4 && dealer.Rank <= 7:
		return blackjack.MoveStand
	case score == 11:
		return blackjack.MoveDouble
	case score == 10 && dealer.Rank >= 2 && dealer.Rank <= 9:
		return blackjack.MoveDouble
	case score == 9 && dealer.Rank >= 3 && dealer.Rank <= 6:
		return blackjack.MoveDouble
	default:
		return blackjack.MoveHit
	}
	// if blackjack.CardsScore(cards) < 17 {
	// 	return blackjack.MoveHit
	// }
	// return blackjack.MoveStand
}

func main() {
	var ai AI

	opts := blackjack.Options{
		Hands: 10000,
		Decks: 3,
	}
	game := blackjack.New(opts)
	averageWinnings := 100
	winnings := 0
	for range averageWinnings {
		winnings += game.Play(ai)
	}
	winnings /= averageWinnings
	fmt.Println("Our AI won/lost:", winnings)
}
