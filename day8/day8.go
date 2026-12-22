package main

import (
	"bufio"
	"fmt"
	"math"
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

func calculateStepsCount(config passwordGeneratorConfig) int {
	minExpansionLength := max(0, config.start+config.length-1-len(config.seed))

	return int(math.Ceil((math.Sqrt(float64(1+8*minExpansionLength)) - 1) / 2.0))
}

func Solve(config passwordGeneratorConfig) string {
	maxSteps := calculateStepsCount(config)
	passwordStart := config.start - 1            // absolute position
	passwordEnd := passwordStart + config.length // absolute position
	bufferLength := 2*maxSteps + len(config.seed)

	password := make([]byte, config.length)
	buffer := make([]byte, bufferLength)
	copy(buffer, []byte(config.seed))

	for i := passwordStart; i < min(passwordEnd, len(config.seed)); i++ {
		password[i-passwordStart] = config.seed[i]
	}

	position := len(config.seed)
	for step := 1; step <= maxSteps; step++ {
		end := position + step
		for i := position; i < min(end, len(buffer)); i++ {
			buffer[i] = buffer[2*step-(i-position)-2]
		}
		for i := max(position, passwordStart); i < min(end, passwordEnd); i++ {
			password[i-passwordStart] = buffer[2*step-(i-position)-2]
		}
		position = end
	}

	return string(password)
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
	fmt.Println("Part2 solution:", Solve2(*config))
}
