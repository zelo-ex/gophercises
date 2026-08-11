package blackjack

import (
	"fmt"
	"strconv"

	"gophercises.local/deck"
)

type Cards []deck.Card

func (cards Cards) String() string {
	scoreString := ""
	for _, card := range cards {
		score := ""
		switch card.Rank {
		case deck.Jack:
			score = "J"
		case deck.Queen:
			score = "Q"
		case deck.King:
			score = "K"
		case deck.Ace:
			score = "A"
		default:
			score = strconv.Itoa(int(card.Rank))
		}
		if scoreString != "" {
			scoreString = fmt.Sprintf("%s, ", scoreString)
		}
		scoreString = fmt.Sprintf("%s%s", scoreString, score)
	}
	return fmt.Sprintf("[%s]", scoreString)
}

type Game struct {
	Deck   Cards
	Player Hand
	Dealer Hand
	Order  State
}

type Hand struct {
	Cards Cards
}

type State int

const (
	StatePlayerTurn State = iota
	StateDealerTurn
	StateHandOver
)

func HandScore(hand Hand) int {
	score, aceCount := 0, 0
	for _, card := range hand.Cards {
		switch card.Rank {
		case deck.Jack, deck.Queen, deck.King:
			score += 10
		case deck.Ace:
			score += 11
			aceCount++
		default:
			score += int(card.Rank)
		}
	}
	for aceCount > 0 && score > 21 {
		score -= 10
		aceCount--
	}
	return score
}
