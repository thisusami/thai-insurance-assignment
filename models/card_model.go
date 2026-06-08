package models

const (
	Spades   string = "Spades"
	Hearts   string = "Hearts"
	Diamonds string = "Diamonds"
	Clubs    string = "Clubs"
)

var AllSuits = []string{Spades, Hearts, Diamonds, Clubs}
var AllRanks = []string{"2", "3", "4", "5", "6", "7", "8", "9", "10", "J", "Q", "K", "A"}

var RankValue = map[string]int{
	"2":  2,
	"3":  3,
	"4":  4,
	"5":  5,
	"6":  6,
	"7":  7,
	"8":  8,
	"9":  9,
	"10": 10,
	"J":  11,
	"Q":  12,
	"K":  13,
	"A":  14,
}

type Card struct {
	Suit string
	Rank string
}
