package stdio

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Prompter struct {
	question string
	size     *uint
}

// fmt.Scan() Alternative
func Prompt(question string, size ...uint) Prompter {
	p := Prompter{question: question}

	if len(size) > 0 {
		s := size[0]
		p.size = &s
	}
	return p
}

func (p Prompter) askRaw() string {
	fmt.Printf("%s", p.question)
	reader := bufio.NewReader(os.Stdin)
	answer, _ := reader.ReadString('\n')
	return strings.TrimSpace(answer)
}

func (p Prompter) askRune() string {
	targetSize := 1
	if p.size != nil {
		if *p.size == 0 {
			return ""
		}
		targetSize = int(*p.size)
	}

	fmt.Printf("%s", p.question)

	reader := bufio.NewReader(os.Stdin)
	var result []rune

	for len(result) < targetSize {
		char, _, err := reader.ReadRune()

		if err != nil {
			break
		}
		if char == '\n' || char == '\r' {
			continue
		}
		result = append(result, char)
	}
	_, _ = reader.ReadString('\n')
	return string(result)
}

// AsString executes the prompt and returns a plain string.
func (p Prompter) AsString() string {
	return p.askRaw()
}

// AsInt executes the prompt, loops if the user types letters, and returns an int.
func (p Prompter) AsInt() int {
	for {
		raw := p.askRaw()
		num, err := strconv.Atoi(raw)
		if err == nil {
			return num
		}
		fmt.Println("  -> [Error] Please enter a valid integers.")
	}
}

// AsFloat executes the prompt, loops if invalid, and returns a float64.
func (p Prompter) AsFloat() float64 {
	for {
		raw := p.askRaw()
		num, err := strconv.ParseFloat(raw, 64)
		if err == nil {
			return num
		}
		fmt.Println("  -> [Error] Please enter a valid decimal number.")
	}
}

// Just like AsInt, but only positive numbers.
func (p Prompter) AsUint() uint {
	for {
		raw := p.askRaw()
		num, err := strconv.ParseUint(raw, 10, 32)
		if err == nil {
			return uint(num)
		}
		fmt.Println("  -> [Error] Please enter a valid positif integers.")
	}
}

// AsRune return character as a string, set how many character do you want stdio.Prompt(message, size).asRune()
func (p Prompter) AsRune() string {
	return p.askRune()
}
