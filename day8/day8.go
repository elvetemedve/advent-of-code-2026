package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

type passwordGeneratorConfig struct {
	seed   string
	start  int
	length int
}

func Solve(config passwordGeneratorConfig) string {
	seed := []rune(config.seed)
	minLength := config.start + config.length - 1
	windowStart := config.start - 1
	windowEnd := config.start - 1 + config.length

	offset := 0
	for step := 1; len(seed) < minLength; step++ {
		// append the characters backward to get it reversed
		for i := step + step - 2 - offset; i >= step-1-offset; i-- {
			seed = append(seed, seed[i])
		}

		// discard prefix and suffix which is never read again
		discardPrefix := min(step-1, config.start-1) - offset
		seed = seed[discardPrefix:min(len(seed), minLength)]
		windowStart -= discardPrefix
		windowEnd -= discardPrefix
		minLength -= discardPrefix
		offset += discardPrefix
	}

	return string(seed[windowStart:windowEnd])
}

func Solve2(config passwordGeneratorConfig) string {
	newConfig := config
	newConfig.start += 100000000000000

	return Solve(newConfig)
}

func parseInput(rows ...string) (*passwordGeneratorConfig, error) {
	var matches []string

	matches = regexp.MustCompile(`Seed: (\S+)`).FindStringSubmatch(rows[0])
	if len(matches) == 0 {
		return nil, fmt.Errorf("cannot parse seed value")
	}
	seed := matches[1]

	matches = regexp.MustCompile(`Password start: (\d+)`).FindStringSubmatch(rows[1])
	if len(matches) == 0 {
		return nil, fmt.Errorf("cannot parse password start value")
	}
	start, err := strconv.Atoi(matches[1])
	if err != nil {
		return nil, err
	}

	matches = regexp.MustCompile(`Password length: (\d+)`).FindStringSubmatch(rows[2])
	if len(matches) == 0 {
		return nil, fmt.Errorf("cannot parse password length value")
	}
	length, err := strconv.Atoi(matches[1])
	if err != nil {
		return nil, err
	}

	return &passwordGeneratorConfig{seed: seed, start: start, length: length}, nil
}

func loadFromFile(filename string) (*passwordGeneratorConfig, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	var rows []string
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())

		if line == "" {
			continue
		}

		rows = append(rows, line)
	}

	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("reading the file %q failed: %w", filename, err)
	}

	config, err := parseInput(rows...)
	if err != nil {
		return nil, err
	}

	return config, nil
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Expected a filename argument only")
		os.Exit(1)
	}

	filename := os.Args[1]

	config, err := loadFromFile(filename)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	fmt.Println("Part1 solution:", Solve(*config))
}
