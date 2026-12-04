// Package ch10exercise solves chapter 10 exercises from Learning Go 2nd edition.
package ch10exercise

import "golang.org/x/exp/constraints"

type Number interface {
	constraints.Integer | constraints.Float
}

// Add takes two integers and returns their sum.
//
// See https://www.mathsisfun.com/numbers/addition.html for more details
func Add[T Number](a, b T) T {
	return a + b
}
