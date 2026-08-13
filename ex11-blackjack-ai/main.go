package main

import (
	"fmt"

	"gophercises.local/blackjack"
	"gophercises.local/deck"
)

type AI struct{}

func softShouldDouble(cards blackjack.Cards, dealer deck.Card) bool {
	score := blackjack.CardsScore(cards)
	switch {
	case (score == 13 || score == 14) &&
		dealer.Rank >= 5 && dealer.Rank <= 6:
		return true
	case (score == 15 || score == 16) &&
		dealer.Rank >= 4 && dealer.Rank <= 6:
		return true
	case score == 17 && dealer.Rank >= 3 && dealer.Rank <= 6:
		return true
	case score == 18 && dealer.Rank >= 3 && dealer.Rank <= 6:
		return true
	default:
		return false
	}
}

func (ai AI) Play(cards blackjack.Cards, dealer deck.Card) blackjack.Move {
	score := blackjack.CardsScore(cards)
	if blackjack.IsSoft(cards) {
		switch {
		case softShouldDouble(cards, dealer):
			return blackjack.MoveDouble
		case score >= 19:
			return blackjack.MoveStand
		case score == 18 && dealer.Rank >= 2 && dealer.Rank <= 8:
			return blackjack.MoveStand
		default:
			return blackjack.MoveHit
		}
	} else {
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
