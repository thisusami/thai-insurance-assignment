package models

type Rule struct {
	Name     string
	Priority float64
}
type WinningHand struct {
	Cards      []Card
	PlayerName string
	RuleName   string
	Priority   float64
}
