package main

import (
	"cmp"
	"fmt"
	"math/rand"
	"slices"
	"sort"
	"thai-insurance-assignment/models"
	"time"
)

func generateDeck() *[]models.Card {
	deck := make([]models.Card, 0, len(models.AllSuits)*len(models.AllRanks))
	for _, suit := range models.AllSuits {
		for _, rank := range models.AllRanks {
			deck = append(deck, models.Card{Suit: suit, Rank: rank})
		}
	}
	return &deck
}

func shuffleCards(cards *[]models.Card) *[]models.Card {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	rng.Shuffle(len(*cards), func(i, j int) {
		(*cards)[i], (*cards)[j] = (*cards)[j], (*cards)[i]
	})
	return cards
}

func dealHand(deck *[]models.Card, count int) []models.Card {
	if count > len(*deck) {
		count = len(*deck)
	}
	drawnCards := (*deck)[:count]
	remainingDeck := (*deck)[count:]
	*deck = remainingDeck
	return drawnCards
}

func evaluateHand(hand []models.Card) models.Rule {
	rankCounts := map[string]int{}
	suitCounts := map[string]int{}
	ranks := make([]int, 0, len(hand))

	for _, card := range hand {
		rankCounts[card.Rank]++
		suitCounts[card.Suit]++
		ranks = append(ranks, models.RankValue[card.Rank])
	}

	sort.Ints(ranks)
	isFlush := len(suitCounts) == 1
	isStraight := isStraight(ranks)

	pairs := 0
	three := false
	four := false

	for _, count := range rankCounts {
		switch count {
		case 4:
			four = true
		case 3:
			three = true
		case 2:
			pairs++
		}
	}
	isWheel := isStraight && ranks[0] == 2 && ranks[len(ranks)-1] == 14

	var decimal float64
	if isStraight {
		if isWheel {
			decimal = encodeDecimal([]int{5})
		} else {
			decimal = encodeDecimal([]int{ranks[len(ranks)-1]})
		}
	} else {
		decimal = encodeDecimal(buildTiebreakerValues(rankCounts))
	}

	switch {
	case isStraight && isFlush && ranks[len(ranks)-1] == 14 && !isWheel:
		return models.Rule{Name: "Royal Flush", Priority: 10 + decimal}
	case isStraight && isFlush:
		return models.Rule{Name: "Straight Flush", Priority: 9 + decimal}
	case four:
		return models.Rule{Name: "Four of a Kind", Priority: 8 + decimal}
	case three && pairs == 1:
		return models.Rule{Name: "Full House", Priority: 7 + decimal}
	case isFlush:
		return models.Rule{Name: "Flush", Priority: 6 + decimal}
	case isStraight:
		return models.Rule{Name: "Straight", Priority: 5 + decimal}
	case three:
		return models.Rule{Name: "Three of a Kind", Priority: 4 + decimal}
	case pairs == 2:
		return models.Rule{Name: "Two Pair", Priority: 3 + decimal}
	case pairs == 1:
		return models.Rule{Name: "One Pair", Priority: 2 + decimal}
	default:
		return models.Rule{Name: "High Card", Priority: 1 + decimal}
	}
}

func buildTiebreakerValues(rankCounts map[string]int) []int {
	byCount := map[int][]int{}
	for rank, count := range rankCounts {
		v := models.RankValue[rank]
		byCount[count] = append(byCount[count], v)
	}
	for k := range byCount {
		sort.Sort(sort.Reverse(sort.IntSlice(byCount[k])))
	}
	result := []int{}
	for _, count := range []int{4, 3, 2, 1} {
		result = append(result, byCount[count]...)
	}
	return result
}

func encodeDecimal(values []int) float64 {
	result := 0.0
	divisor := 1e2
	for _, v := range values {
		result += float64(v) / divisor
		divisor *= 1e2
	}
	return result
}

func isStraight(sortedRanks []int) bool {
	if len(sortedRanks) == 0 {
		return false
	}
	if len(sortedRanks) == 5 && sortedRanks[0] == 2 && sortedRanks[1] == 3 && sortedRanks[2] == 4 && sortedRanks[3] == 5 && sortedRanks[4] == 14 {
		return true
	}
	for i := 1; i < len(sortedRanks); i++ {
		if sortedRanks[i] != sortedRanks[i-1]+1 {
			return false
		}
	}

	return true
}

func main() {
	deck := generateDeck()
	deck = shuffleCards(deck)
	priority := make([]models.WinningHand, 0)
	for i := 1; i <= 5; i++ {
		hand := dealHand(deck, 5)
		rule := evaluateHand(hand)
		priority = append(priority, models.WinningHand{Cards: hand, PlayerName: fmt.Sprintf("%d", i), RuleName: rule.Name, Priority: rule.Priority})
		fmt.Println("Player", i)
		fmt.Println("Poker Hand:")
		for _, card := range hand {
			fmt.Printf("- %s of %s", card.Rank, card.Suit)
		}
		fmt.Printf("\nRule: %s\n", rule.Name)
		fmt.Printf("Priority: %.5f\n", rule.Priority)
		fmt.Println()
	}
	slices.SortFunc(priority, func(a, b models.WinningHand) int {
		return cmp.Compare(b.Priority, a.Priority)
	})

	fmt.Println("All players sorted by priority:")
	for i, player := range priority {
		fmt.Printf("%d. Player %s with %s\n", i+1, player.PlayerName, player.RuleName)
	}
	fmt.Printf("\nWinner: Player %s with %s \n", priority[0].PlayerName, priority[0].RuleName)
}
