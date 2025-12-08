package main

import (
	"fmt"
	"math"
	"strconv"
)

func FibonacciIterative(n int) int {
	if n < 0 {
		return n
	}

	a, b := 0, 1
	for i := 0; i < n; i++ {
		a, b = b, a+b
	}
	return a
}

func FibonacciRecursive(n int) int {
	if n < 0 {
		return n
	}
	if n == 0 {
		return 0
	}
	if n == 1 {
		return 1
	}
	return FibonacciRecursive(n-1) + FibonacciRecursive(n-2)
}

func IsPrime(n int) bool {
	if n <= 1 {
		return false
	}
	if n == 2 {
		return true
	}
	if n%2 == 0 {
		return false
	}

	limit := int(math.Sqrt(float64(n)))
	for i := 3; i <= limit; i += 2 {
		if n%i == 0 {
			return false
		}
	}
	return true
}

func IsBinaryPalindrome(n int) bool {
	if n < 0 {
		return false
	}
	bin := strconv.FormatInt(int64(n), 2)

	i, j := 0, len(bin)-1
	for i < j {
		if bin[i] != bin[j] {
			return false
		}
		i++
		j--
	}
	return true
}

func ValidParentheses(s string) bool {
	pairs := map[rune]rune{
		')': '(',
		']': '[',
		'}': '{',
	}

	var stack []rune

	for _, ch := range s {
		switch ch {
		case '(', '[', '{':
			stack = append(stack, ch)
		case ')', ']', '}':
			if len(stack) == 0 {
				return false
			}
			top := stack[len(stack)-1]
			if top != pairs[ch] {
				return false
			}
			stack = stack[:len(stack)-1]
		default:
			return false
		}
	}

	return len(stack) == 0
}

func Increment(num string) int {
	if len(num) == 0 {
		return 0
	}

	for _, ch := range num {
		if ch != '0' && ch != '1' {
			return 0
		}
	}

	value, err := strconv.ParseInt(num, 2, 64)
	if err != nil {
		return 0
	}
	return int(value) + 1
}

func testFibonacciIterative() {
	fmt.Println("=== FibonacciIterative tests ===")
	tests := []struct {
		n, want int
	}{
		{0, 0},
		{1, 1},
		{5, 5},
		{10, 55},
		{-3, -3},
	}
	for _, tt := range tests {
		got := FibonacciIterative(tt.n)
		if got != tt.want {
			fmt.Printf("FAIL: FibonacciIterative(%d) = %d, want %d\n", tt.n, got, tt.want)
		} else {
			fmt.Printf("OK:   FibonacciIterative(%d) = %d\n", tt.n, got)
		}
	}
}

func testFibonacciRecursive() {
	fmt.Println("=== FibonacciRecursive tests ===")
	tests := []struct {
		n, want int
	}{
		{0, 0},
		{1, 1},
		{5, 5},
		{10, 55},
		{-4, -4},
	}
	for _, tt := range tests {
		got := FibonacciRecursive(tt.n)
		if got != tt.want {
			fmt.Printf("FAIL: FibonacciRecursive(%d) = %d, want %d\n", tt.n, got, tt.want)
		} else {
			fmt.Printf("OK:   FibonacciRecursive(%d) = %d\n", tt.n, got)
		}
	}
}

func testIsPrime() {
	fmt.Println("=== IsPrime tests ===")
	tests := []struct {
		n    int
		want bool
	}{
		{-5, false},
		{0, false},
		{1, false},
		{2, true},
		{3, true},
		{4, false},
		{15, false},
		{29, true},
		{97, true},
	}
	for _, tt := range tests {
		got := IsPrime(tt.n)
		if got != tt.want {
			fmt.Printf("FAIL: IsPrime(%d) = %v, want %v\n", tt.n, got, tt.want)
		} else {
			fmt.Printf("OK:   IsPrime(%d) = %v\n", tt.n, got)
		}
	}
}

func testIsBinaryPalindrome() {
	fmt.Println("=== IsBinaryPalindrome tests ===")
	tests := []struct {
		n    int
		want bool
	}{
		{0, true},
		{1, true},
		{3, true},
		{5, true},
		{7, true},
		{6, false},
		{8, false},
		{-1, false},
	}
	for _, tt := range tests {
		got := IsBinaryPalindrome(tt.n)
		if got != tt.want {
			fmt.Printf("FAIL: IsBinaryPalindrome(%d) = %v, want %v\n", tt.n, got, tt.want)
		} else {
			fmt.Printf("OK:   IsBinaryPalindrome(%d) = %v\n", tt.n, got)
		}
	}
}

func testValidParentheses() {
	fmt.Println("=== ValidParentheses tests ===")
	tests := []struct {
		s    string
		want bool
	}{
		{"", true},
		{"[]{}()", true},
		{"[{}]", true},
		{"[{()}]", true},
		{"[{]}", false},
		{"[", false},
		{"]", false},
		{"[}{]", false},
		{"([)]", false},
		{"abc", false},
	}
	for _, tt := range tests {
		got := ValidParentheses(tt.s)
		if got != tt.want {
			fmt.Printf("FAIL: ValidParentheses(%q) = %v, want %v\n", tt.s, got, tt.want)
		} else {
			fmt.Printf("OK:   ValidParentheses(%q) = %v\n", tt.s, got)
		}
	}
}

func testIncrement() {
	fmt.Println("=== Increment tests ===")
	tests := []struct {
		s    string
		want int
	}{
		{"0", 1},
		{"1", 2},
		{"10", 3},
		{"101", 6},
		{"111", 8},
		{"1001", 10},
		{"", 0},
		{"102", 0},
		{"abc", 0},
		{"0001", 2},
	}
	for _, tt := range tests {
		got := Increment(tt.s)
		if got != tt.want {
			fmt.Printf("FAIL: Increment(%q) = %d, want %d\n", tt.s, got, tt.want)
		} else {
			fmt.Printf("OK:   Increment(%q) = %d\n", tt.s, got)
		}
	}
}

func main() {
	fmt.Println("Demo:")
	fmt.Println("FibonacciIterative(10):", FibonacciIterative(10))         // очікуємо 55
	fmt.Println("FibonacciRecursive(10):", FibonacciRecursive(10))         // очікуємо 55
	fmt.Println("IsPrime(2):", IsPrime(2))                                 // true
	fmt.Println("IsPrime(15):", IsPrime(15))                               // false
	fmt.Println("IsPrime(29):", IsPrime(29))                               // true
	fmt.Println("IsBinaryPalindrome(7):", IsBinaryPalindrome(7))           // true (111)
	fmt.Println("IsBinaryPalindrome(6):", IsBinaryPalindrome(6))           // false (110)
	fmt.Println(`ValidParentheses("[]{}()"):`, ValidParentheses("[]{}()")) // true
	fmt.Println(`ValidParentheses("[{]}"):`, ValidParentheses("[{]}"))     // false
	fmt.Println(`Increment("101") ->`, Increment("101"))                   // 6
}
