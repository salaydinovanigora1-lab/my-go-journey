package main

import "fmt"

// func swap[T any](a, b T) (T, T) {
// 	return b, a
// }

type Stack[T any] struct {
	elements []T
}

func (s *Stack[T]) Push(element T) {
	s.elements = append(s.elements, element)
}

func (s *Stack[T]) Pop() (T, bool) {
	if len(s.elements) == 0 {
		var zero T
		return zero, false
	}
	element := s.elements[len(s.elements)-1]
	s.elements = s.elements[:len(s.elements)-1]
	return element, true
}
func (s *Stack[T]) isEmpty() bool {
	return len(s.elements) == 0
}

func (s Stack[T]) PrintAll() {
	if len(s.elements) == 0 {
		fmt.Println("The stack is empty.")
		return
	}
	fmt.Print("Stack elements")
	for _, element := range s.elements {
		fmt.Println(element)
	}
	fmt.Println()
}

func main() {

	// x, y := 1, 2
	// x, y = swap(x, y)
	// fmt.Println(x, y)

	// x1, y1 := "Nigora", "Nigina"
	// x1, y1 = swap(x1, y1)
	// fmt.Println(x1, y1)

	intStack := Stack[int]{}
	intStack.Push(1)
	intStack.Push(2)
	intStack.Push(3)
	intStack.PrintAll()
	fmt.Println(intStack.Pop())
	intStack.PrintAll()
	fmt.Println(intStack.Pop())
	fmt.Println("Is stack empty:", intStack.isEmpty())
	fmt.Println(intStack.Pop())
	fmt.Println("Is stack empty:", intStack.isEmpty())

	stringStack := Stack[string]{}
	stringStack.Push("Hello")
	stringStack.Push("Samarkand")
	stringStack.Push("Nigora")
	stringStack.PrintAll()
	fmt.Println(stringStack.Pop())
	fmt.Println("Is stringStack empty:", stringStack.isEmpty())
	stringStack.PrintAll()
	fmt.Println(stringStack.Pop())
	fmt.Println(stringStack.Pop())
	fmt.Println("Is stringStack empty:", stringStack.isEmpty())
}
