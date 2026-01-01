// L1.20 — разворот слов в предложении.
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// reverse разворачивает часть среза рун на месте.
func reverse(r []rune, l, rgt int) {
	for l < rgt {
		r[l], r[rgt] = r[rgt], r[l]
		l++
		rgt--
	}
}

func main() {
	fmt.Println("Введите строку и нажмите Enter:")

	in := bufio.NewReader(os.Stdin)
	s, _ := in.ReadString('\n')
	s = strings.TrimRight(s, "\r\n")

	// работа с рунами для поддержки Unicode
	r := []rune(s)

	// разворот всей строки целиком
	reverse(r, 0, len(r)-1)

	// разворот каждого слово отдельно
	start := 0
	for i := 0; i <= len(r); i++ {
		if i == len(r) || r[i] == ' ' {
			reverse(r, start, i-1)
			start = i + 1
		}
	}

	fmt.Println(string(r))
}
