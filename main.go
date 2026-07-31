package main

import (
	"flag"
	"fmt"
	"strconv"
)

func main() {
	newlines := flag.Bool("n", false, "print all primes on separate lines")
	flag.Parse()
	print_newlines := *newlines
	if len(flag.Args()) != 1 {
		fmt.Println("Usage: primes <number>")
		return
	}

	n, err := strconv.Atoi(flag.Arg(0))
	if err != nil {
		fmt.Println("Invalid number:", flag.Arg(0))
		return
	}

	for _, prime := range sieve(n) {
		if print_newlines {
			fmt.Println(prime)
		} else {
			fmt.Printf("%d ", prime)
		}
	}
	if !print_newlines {
		fmt.Println()
	}
}

func sieve(n int) []int {
	flags := make([]bool, n+1)

	for i := range flags {
		flags[i] = true
	}
	flags[0] = false
	flags[1] = false
	p := 2
	for p*p <= n {
		if flags[p] {
			for i := p * p; i <= n; i = i + p {
				flags[i] = false
			}
		}
		p++
	}
	var primes []int
	for i := range flags {
		if flags[i] {
			primes = append(primes, i)
		}
	}
	return primes
}
