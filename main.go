package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	input, outPath, help, err := parseArgs(args)
	if err != nil {
		fmt.Fprintln(stderr, "jcanon:", err)
		return 2
	}
	if help {
		printUsage(stdout)
		return 0
	}

	data, err := readInput(input, stdin)
	if err != nil {
		fmt.Fprintln(stderr, "jcanon:", err)
		return 1
	}
	canonical, err := canonicalize(data)
	if err != nil {
		fmt.Fprintln(stderr, "jcanon:", err)
		return 1
	}
	canonical = append(canonical, '\n')

	if outPath == "" || outPath == "-" {
		if _, err := stdout.Write(canonical); err != nil {
			fmt.Fprintln(stderr, "jcanon:", err)
			return 1
		}
		return 0
	}
	if err := os.WriteFile(outPath, canonical, 0o644); err != nil {
		fmt.Fprintln(stderr, "jcanon:", err)
		return 1
	}
	return 0
}

func parseArgs(args []string) (input, outPath string, help bool, err error) {
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "--help", "-h":
			help = true
		case "--out", "-o":
			if i+1 >= len(args) {
				return "", "", false, fmt.Errorf("%s needs a path", arg)
			}
			outPath = args[i+1]
			i++
		default:
			if strings.HasPrefix(arg, "-") && arg != "-" {
				return "", "", false, fmt.Errorf("unknown flag %s", arg)
			}
			if input != "" {
				return "", "", false, fmt.Errorf("multiple inputs")
			}
			input = arg
		}
	}
	if !help && input == "" {
		return "", "", false, fmt.Errorf("missing input file")
	}
	return input, outPath, help, nil
}

func readInput(path string, stdin io.Reader) ([]byte, error) {
	if path == "-" {
		return io.ReadAll(stdin)
	}
	return os.ReadFile(path)
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "usage: jcanon [--out out.json] in.json")
	fmt.Fprintln(w, "       jcanon - --out out.json")
}
