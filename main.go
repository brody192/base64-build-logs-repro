package main

import (
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args) < 2 || len(os.Args) > 2 {
		fmt.Println("Usage: go run main.go <number_groups>")
		os.Exit(1)
	}

	numNumberGroups, err := strconv.Atoi(os.Args[1])
	if err != nil || numNumberGroups <= 0 {
		fmt.Println("Error: Please provide a valid positive integer for number groups")
		os.Exit(1)
	}

	builder := strings.Builder{}
	builder.Grow(numNumberGroups * 11)

	for i := range numNumberGroups {
		number := rand.Int63()%9000000000 + 1000000000

		builder.WriteString(strconv.FormatInt(number, 10))

		if i < (numNumberGroups - 1) {
			builder.WriteByte(' ')
		}
	}

	fmt.Println(builder.String())
}
