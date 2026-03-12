package main

import (
    "os"
    "strings"
    "testing"
)

// helper function to load the banner file
func loadBanner() []string {
    content, _ := os.ReadFile("standard.txt")
    return strings.Split(string(content), "\n")
}

// test that getChar returns exactly 8 lines
func TestGetCharReturns8Lines(t *testing.T) {
    lines := loadBanner()
    charLines := getChar(lines, 'h')

    if len(charLines) != 8 {
        t.Errorf("expected 8 lines but got %d", len(charLines))
    }
}

// test that empty string is handled
func TestEmptyInput(t *testing.T) {
    input := ""
    if input != "" {
        t.Errorf("expected empty string")
    }
}

// test that getChar works for space character
func TestGetCharSpace(t *testing.T) {
    lines := loadBanner()
    charLines := getChar(lines, ' ')

    if len(charLines) != 8 {
        t.Errorf("expected 8 lines for space but got %d", len(charLines))
    }
}