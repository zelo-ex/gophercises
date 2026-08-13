package blackjack

import (
	"fmt"
	"strconv"

	"gophercises.local/deck"
)

type Cards []deck.Card

type Hand struct {
	Cards Cards
}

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

	decks int
	hands int
}

func (game *Game) Play(ai AI) int {
	winnings := 0
	for range game.hands {
		res := game.playHand(ai)
		winnings += res
	}
	return winnings
}

func (game *Game) playHand(ai AI) int {
	game.deal()

	bet := 1
	for {
		statusDealerTurn := false
		move := ai.Play(game.Player.Cards, game.Dealer.Cards[0])
		switch move {
		case MoveHit:
			game.Player.Cards = append(game.Player.Cards,
				game.draw())
			if HandScore(game.Player) > 21 {
				return -bet
			}
		case MoveDouble:
			bet *= 2
			game.Player.Cards = append(game.Player.Cards,
				game.draw())
			if HandScore(game.Player) > 21 {
				return -bet
			}
			statusDealerTurn = true
		case MoveStand:
			statusDealerTurn = true
		}
		if statusDealerTurn {
			break
		}
	}
	for HandScore(game.Dealer) <= 16 {
		game.Dealer.Cards = append(
			game.Dealer.Cards,
			game.draw(),
		)
	}
	if HandScore(game.Dealer) > 21 {
		return bet
	}
	p, d := HandScore(game.Player), HandScore(game.Dealer)
	if p > d {
		return bet
	} else if p < d {
		return -bet
	} else {
		return 0
	}
}

func (game *Game) deal() {
	game.Player.Cards = nil
	game.Dealer.Cards = nil
	game.Player.Cards = append(game.Player.Cards,
		game.draw(), game.draw())
	game.Dealer.Cards = append(game.Dealer.Cards,
		game.draw(), game.draw())
}

func (game *Game) draw() deck.Card {
	if len(game.Deck) == 0 {
		game.Deck = deck.New(
			deck.Multiply(game.decks),
			deck.Shuffle(),
		)
	}
	card := game.Deck[0]
	game.Deck = game.Deck[1:]
	return card
}

type State int

const (
	StatePlayerTurn State = iota
	StateDealerTurn
	StateHandOver
)

func HandScore(hand Hand) int {
	return CardsScore(hand.Cards)
}

func CardsScore(cards Cards) int {
	score, aceCount := 0, 0
	for _, card := range cards {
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

func IsSoft(cards Cards) bool {
	score := 0
	hasAce := false
	for _, card := range cards {
		if card.Rank == deck.Ace {
			hasAce = true
			score += 11
		} else if card.Rank >= deck.Ten {
			score += 10
		} else {
			score += int(card.Rank)
		}
	}
	return hasAce && score <= 21
}

type Options struct {
	Hands int
	Decks int
}

type Move int

const (
	MoveHit Move = iota
	MoveStand
	MoveDouble
)

type AI interface {
	Play(hand Cards, dealer deck.Card) Move
}

func New(opts Options) *Game {
	cards := deck.New(
		deck.Multiply(opts.Decks),
		deck.Shuffle(),
	)
	return &Game{
		Deck: cards,

		decks: opts.Decks,
		hands: opts.Hands,
	}
}
