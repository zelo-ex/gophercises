package main

import (
	"fmt"
	"log"
	"strconv"

	"deck"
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

func main() {
	game := Game{}

	game.Deck = deck.New(deck.Shuffle())
	game.Player.Cards = append(game.Player.Cards, game.Deck[0], game.Deck[1])
	game.Deck = game.Deck[2:]
	game.Dealer.Cards = append(game.Dealer.Cards, game.Deck[0], game.Deck[1])
	game.Deck = game.Deck[2:]

	fmt.Printf("(Dealer) Visible card : %s\n", Cards{game.Dealer.Cards[0]})

	for {
		fmt.Printf("(Player) Cards : %s\n", game.Player.Cards)
		fmt.Printf("(Player) Cards score : %d\n", HandScore(game.Player))
		fmt.Println("(Player) Hit or Stand? (h/s): ")
		var input string
		_, err := fmt.Scanln(&input)
		if err != nil {
			log.Fatal(err)
		}
		if input == "h" {
			game.Player.Cards = append(game.Player.Cards, game.Deck[0])
			game.Deck = game.Deck[1:]
			if HandScore(game.Player) > 21 {
				fmt.Printf("(Player) Cards : %s\n", game.Dealer.Cards)
				fmt.Printf("(Player) Cards score : %d\n", HandScore(game.Player))
				fmt.Println("(Player) You bust, the dealer wins.")
				return
			}
		} else if input == "s" {
			break
		}
	}

	fmt.Printf("(Dealer) Cards : %s\n", game.Dealer.Cards)
	fmt.Printf("(Dealer) Cards score : %d\n", HandScore(game.Dealer))
	for HandScore(game.Dealer) <= 16 {
		game.Dealer.Cards = append(game.Dealer.Cards, game.Deck[0])
		game.Deck = game.Deck[1:]
		fmt.Printf("(Dealer) Hit : %s\n", game.Dealer.Cards)
		fmt.Printf("(Dealer) Cards score : %d\n", HandScore(game.Dealer))
	}
	if HandScore(game.Dealer) > 21 {
		fmt.Println("(Player) The dealer busts, you win.")
		return
	}

	playerScore, dealerScore := HandScore(game.Player), HandScore(game.Dealer)
	if playerScore > dealerScore {
		fmt.Println("(Player) You win.")
	} else if playerScore < dealerScore {
		fmt.Println("(Player) The dealer wins.")
	} else {
		fmt.Println("(Player) In a dead heat.")
	}
}
