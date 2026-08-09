// Package deck provides A playing card deck implementation.
//
// It supports creating edcks and performing operations such as shuffling, sorting, and filtering.
package deck

//go:generate stringer -type=Suit
//go:generate stringer -type=Rank

import (
	"fmt"
	"math/rand/v2"
	"sort"
)

// Suit defined as the type of card suit.
type Suit uint8

// Rank defined as the type of card rank.
type Rank uint8

// Card represents a single playing card with a Suit and a Rank.
type Card struct {
	Suit
	Rank
}

const (
	Spade Suit = iota
	Diamond
	Heart
	Club
	Joker
)

const (
	_ Rank = iota
	Ace
	Two
	Three
	Four
	Five
	Six
	Seven
	Eight
	Nine
	Ten
	Jack
	Queen
	King
)

func (card Card) String() string {
	return fmt.Sprintf("%s of %s", card.Rank, card.Suit)
}

type cardFunc func([]Card) []Card

// Shuffle returns a function that randomly shuffles the deck.
//
// It is intended to be used as a functional option for New.
func Shuffle() cardFunc {
	return func(cards []Card) []Card {
		rand.Shuffle(len(cards), func(i, j int) {
			cards[i], cards[j] = cards[j], cards[i]
		})
		return cards
	}
}

// Multiply returns a function that duplicates the deck n times.
// It is intended to be used as a functional option for New.
func Multiply(n int) cardFunc {
	return func(cards []Card) []Card {
		var ret []Card
		for range n {
			ret = append(ret, cards...)
		}
		return ret
	}
}

// Sort returns a function that sort the deck
// when it meets the passed-in function less.
//
// It is intended to be used as a functional option for New.
func Sort(less func([]Card) func(i, j int) bool) cardFunc {
	return func(cards []Card) []Card {
		sort.Slice(cards, less(cards))
		return cards
	}
}

// Filter returns a function that filter the deck
// when there is a card that does not match the passed-in function f.
//
// It is intended to be used as a functional option for New.
func Filter(f func(card Card) bool) cardFunc {
	return func(cards []Card) []Card {
		var ret []Card
		for _, c := range cards {
			if !f(c) {
				ret = append(ret, c)
			}
		}
		return ret
	}
}

// New creates a new deck of cards.
// It accepts optional functional options to transform the deck,
//
// such as Shuffle, Multiply, and Filter.
func New(opts ...cardFunc) []Card {
	var cards []Card
	for suit := Spade; suit <= Club; suit++ {
		for rank := Ace; rank <= King; rank++ {
			cards = append(cards, Card{Suit: suit, Rank: rank})
		}
	}

	for _, opt := range opts {
		cards = opt(cards)
	}

	return cards
}
