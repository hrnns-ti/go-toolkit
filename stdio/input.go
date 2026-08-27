package stdio

import (
	"bufio"
	"fmt"
	"io"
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

func (p Prompter) askRaw() (string, error) {
	fmt.Printf("%s", p.question)
	reader := bufio.NewReader(os.Stdin)
	answer, err := reader.ReadString('\n')

	trimmed := strings.TrimSpace(answer)
	if err != nil {
		if err == io.EOF && len(trimmed) > 0 {
			return trimmed, nil
		}
		return trimmed, err
	}
	return trimmed, nil
}

func (p Prompter) askRune() string {
	if p.size == nil || *p.size == 0 {
		return ""
	}

	targetSize := int(*p.size)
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
	res, _ := p.askRaw()
	return res
}

// AsInt executes the prompt, loops if the user types letters, and returns an int.
func (p Prompter) AsInt() int {
	for {
		raw, errRead := p.askRaw()
		if errRead != nil && raw == "" {
			return 0
		}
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
		raw, errRead := p.askRaw()
		if errRead != nil && raw == "" {
			return 0
		}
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
		raw, errRead := p.askRaw()
		if errRead != nil && raw == "" {
			return 0
		}
		num, err := strconv.ParseUint(raw, 10, 32)
		if err == nil {
			return uint(num)
		}
		fmt.Println("  -> [Error] Please enter a valid positif integers.")
	}
}

// AsRune return character as a string, set how many character do you want by stdio.Prompt(message, size).asRune()
func (p Prompter) AsRune() string {
	return p.askRune()
}

// AsConfirm return boolean, yes parameter will return true, no will return false.
func (p Prompter) AsConfirm(yes string, no string) bool {
	confirm := false
	for {
		answer, errRead := p.askRaw()
		if errRead != nil && answer == "" {
			return false
		}
		if strings.EqualFold(answer, yes) {
			confirm = true
			break
		} else if strings.EqualFold(answer, no) {
			break
		} else {
			fmt.Println("  -> [Error] Please enter a valid answer.")
		}
	}
	return confirm
}
