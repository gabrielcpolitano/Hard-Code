package blackjack

// ParseCard returns the integer value of a card following blackjack ruleset.
func ParseCard(card string) int {
	switch card {
	case "ace":
		return 11
	case "two":
		return 2
	case "three":
		return 3
	case "four":
		return 4
	case "five":
		return 5
	case "six":
		return 6
	case "seven":
		return 7
	case "eight":
		return 8
	case "nine":
		return 9
	case "ten":
		return 10
	case "jack":
		return 10
	case "queen":
		return 10
	case "king":
		return 10
	default:
		return 0
	}
}

// FirstTurn returns the decision for the first turn, given two cards of the
// player and one card of the dealer.
func FirstTurn(card1, card2, dealerCard string) string {
	var value_card1 = ParseCard(card1)
	var value_card2 = ParseCard(card2)
	var sum_my_cards = value_card1 + value_card2
	var value_dealer_card = ParseCard(dealerCard)

	switch {
	case sum_my_cards <= 11:
		return "H"
	case card1 == "ace" && card2 == "ace":
		return "P"
	case sum_my_cards == 21 && value_dealer_card != 10 && value_dealer_card != 11:
		return "W"
	case sum_my_cards == 21 && value_dealer_card >= 10:
		return "S"
	case sum_my_cards >= 17 && sum_my_cards <= 20:
		return "S"
	case (sum_my_cards >= 12 || sum_my_cards <= 16) && value_dealer_card >= 7:
		return "H"
	case (sum_my_cards >= 12 || sum_my_cards <= 16) && value_dealer_card < 7:
		return "S"
	default:
		return "0"
	}

}
