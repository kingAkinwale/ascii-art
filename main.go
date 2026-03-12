package main

import (
	"fmt"
	"os"
	"strings"
)

func getChar(lines []string, c rune) []string {
	index := (int(c) - 32) * 9      // finds where the character starts in the file
	return lines[index+1 : index+9] // returns the 8 lines for the character
}

func main() {
	if len(os.Args) != 2 { // counts if the item in the list of the argument and check if it is not 2
		fmt.Println("usage: go run . <string>") // print this helpful guide message on how to use the program
		return                                  // stops the program immediately
	}

	input := os.Args[1] // whatever is typed is saved in the input
	if input == "" {
		return
	}

	// reading banner files
	content, err := os.ReadFile("standard.txt") // opens the file and read everything in it
	if err != nil {                             // if file is missing or something is wrong
		fmt.Println("Error Reading File:", err)
		return
	}

	// split the file into individual lines
	lines := strings.Split(string(content), "\n")

	//split input by newline \n
	words := strings.Split(input, "\\n")

	// loops through each word
	for i, word := range words {
		if word == "" { // if word is empty just print a blank line
			if i != 0 {
				fmt.Println()
			}
			continue
		}
		for row := 0; row < 8; row++ { // loops 8 times one for each row of the character
			for _, c := range word { //loops through every character in the input string
				charLines := getChar(lines, c) // get the 8 lines for the character
				fmt.Print(charLines[row])
			}
			fmt.Println()
		}

	}

}
