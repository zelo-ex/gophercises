package main

import (
	"fmt"
	"log"

	"gophercises.local/blackjack"
	"gophercises.local/deck"
)

func main() {
	game := blackjack.Game{}

	game.Deck = deck.New(deck.Shuffle())
	game.Player.Cards = append(game.Player.Cards, game.Deck[0], game.Deck[1])
	game.Deck = game.Deck[2:]
	game.Dealer.Cards = append(game.Dealer.Cards, game.Deck[0], game.Deck[1])
	game.Deck = game.Deck[2:]

	fmt.Printf("(Dealer) Visible card : %s\n", blackjack.Cards{game.Dealer.Cards[0]})

	for {
		fmt.Printf("(Player) Cards : %s\n", game.Player.Cards)
		fmt.Printf("(Player) Cards score : %d\n", blackjack.HandScore(game.Player))
		fmt.Println("(Player) Hit or Stand? (h/s): ")
		var input string
		_, err := fmt.Scanln(&input)
		if err != nil {
			log.Fatal(err)
		}
		if input == "h" {
			game.Player.Cards = append(game.Player.Cards, game.Deck[0])
			game.Deck = game.Deck[1:]
			if blackjack.HandScore(game.Player) > 21 {
				fmt.Printf("(Player) Cards : %s\n", game.Dealer.Cards)
				fmt.Printf("(Player) Cards score : %d\n",
					blackjack.HandScore(game.Player))
				fmt.Println("(Player) You bust, the dealer wins.")
				return
			}
		} else if input == "s" {
			break
		}
	}

	fmt.Printf("(Dealer) Cards : %s\n", game.Dealer.Cards)
	fmt.Printf("(Dealer) Cards score : %d\n", blackjack.HandScore(game.Dealer))
	for blackjack.HandScore(game.Dealer) <= 16 {
		game.Dealer.Cards = append(game.Dealer.Cards, game.Deck[0])
		game.Deck = game.Deck[1:]
		fmt.Printf("(Dealer) Hit : %s\n", game.Dealer.Cards)
		fmt.Printf("(Dealer) Cards score : %d\n", blackjack.HandScore(game.Dealer))
	}
	if blackjack.HandScore(game.Dealer) > 21 {
		fmt.Println("(Player) The dealer busts, you win.")
		return
	}

	playerScore := blackjack.HandScore(game.Player)
	dealerScore := blackjack.HandScore(game.Dealer)
	if playerScore > dealerScore {
		fmt.Println("(Player) You win.")
	} else if playerScore < dealerScore {
		fmt.Println("(Player) The dealer wins.")
	} else {
		fmt.Println("(Player) In a dead heat.")
	}
}
