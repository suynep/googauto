package ui

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

type CustomColor string

var greenStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#7aff75ff"))
var purpleStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#7D56F4"))
var blueStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#73ccffff"))

const (
	Red       CustomColor = "#ff0000"
	LightPink CustomColor = "#ffa2eeff"
)

func Check(e error) {
	if e != nil {
		panic(e)
	}
}

func GetSearchInput(flags *map[string]*string) {
	// var searchTerm string
	fmt.Printf("%s", greenStyle.Render("Enter Search Term: "))
	// _, err := fmt.Scanln(&searchTerm)
	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	input = strings.TrimSpace(input)
	Check(err)
	(*flags)["search"] = &input
}

func GetNumberInput(flags *map[string]*string) {
	fmt.Printf("%s", purpleStyle.Render("Enter Number of Results to return: "))
	// _, err := fmt.Scanln(&searchTerm)
	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	input = strings.TrimSpace(input)
	Check(err)
	(*flags)["number"] = &input
}

func GetKeyInput(envs *map[string]string) {
	fmt.Printf("%s", greenStyle.Render("Enter the API key: "))
	// _, err := fmt.Scanln(&searchTerm)
	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	input = strings.TrimSpace(input)
	Check(err)
	(*envs)["GOOGLE_API_KEY"] = input
}

func DisplayStylisticOp(op string, color CustomColor) {
	// display lipgloss-styled output to the terminal
	var customStyle lipgloss.Style
	if color != "" {
		customStyle = lipgloss.NewStyle().Foreground(lipgloss.Color(color))
	} else {
		customStyle = blueStyle
	}
	fmt.Printf("%s\n", customStyle.Render(op))
}
