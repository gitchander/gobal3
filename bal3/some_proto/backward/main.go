package main

import (
	"fmt"
	"iter"
)

func main() {
	n := 8
	handleFunc(n, backward1)
	handleFunc(n, backward2)
	handleFunc(n, backward3)
	handleFunc(n, backward4)
	handleFunc(n, backward5)
	handleFunc(n, backward6)
	handleFunc(n, backward7)
	handleFunc(n, backward8)
}

type backwardFunctor = func(n int, f func(int) bool)

func handleFunc(n int, bf backwardFunctor) {
	bf(n, func(i int) bool {
		fmt.Printf("%d, ", i)
		return true
	})
	fmt.Println()
}

func backward1(n int, f func(int) bool) {
	for i := n - 1; i >= 0; i-- {
		if !f(i) {
			return
		}
	}
}

func backward2(n int, f func(int) bool) {
	for i := n; i > 0; i-- {
		if !f(i - 1) {
			return
		}
	}
}

func backward3(n int, f func(int) bool) {
	for i := n; i > 0; {
		i--
		if !f(i) {
			return
		}
	}
}

func backward4(n int, f func(int) bool) {
	for i := 0; i < n; i++ {
		j := n - 1 - i
		if !f(j) {
			return
		}
	}
}

//------------------------------------------------------------------------------

// backwardCondition, stepDown, dec, nextDown, revStep, down
func nextDown(n *int) bool {
	if n == nil {
		return false
	}
	k := *n
	*n = k - 1
	return k > 0
}

func backward5(n int, f func(int) bool) {
	for i := n; nextDown(&i); {
		if !f(i) {
			return
		}
	}
}

//------------------------------------------------------------------------------

func backwardIter(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := n; i > 0; {
			i--

			if !(yield(i)) {
				return
			}
		}
	}
}

func backward6(n int, f func(int) bool) {
	for i := range backwardIter(n) {
		if !f(i) {
			return
		}
	}
}

//------------------------------------------------------------------------------

func backwardFunc(n int, f func(int) bool) {
	for i := n; i > 0; {
		i--
		if !f(i) {
			break
		}
	}
}

func backward7(n int, f func(int) bool) {
	backwardFunc(n, f)
}

//------------------------------------------------------------------------------

type backIter struct {
	n int
}

func newBackIter(n int) *backIter {
	return &backIter{
		n: n,
	}
}

func (p *backIter) Prev() bool {
	k := p.n
	p.n = k - 1
	return k > 0
}

func (p *backIter) Value() int {
	return p.n
}

func backward8(n int, f func(int) bool) {
	for bi := newBackIter(n); bi.Prev(); {
		if !f(bi.Value()) {
			return
		}
	}
}

//------------------------------------------------------------------------------
