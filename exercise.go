// This package provides a unique and yet useful function
// that allow concepts to be conceived and processed not only
// by machines and humans, but also by ideas themselves
package go_exercise

import (
	"golang.org/x/exp/constraints"
)

type Number interface {
	constraints.Integer | constraints.Float
}

// Add adds two numbers as described [here]
//
// [here]: https://www.mathsisfun.com/numbers/addition.html
func Add[T Number](x, y T) T {
	return x + y
}
