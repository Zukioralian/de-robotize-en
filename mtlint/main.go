package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	prompt := flag.Bool("prompt", false, "print suggested fixes for findings")
	disable := flag.String("disable", "", "comma-separated rule codes to skip")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "Usage: mtlint [--prompt] [--disable CODE,...] <file>\n")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}
	data, err := os.ReadFile(flag.Arg(0))
	if err != nil {
		fmt.Fprintln(os.Stderr, "mtlint:", err)
		os.Exit(2)
	}
	disabled := parseDisabled(*disable)
	findings := Lint(string(data), disabled)
	if len(findings) == 0 {
		fmt.Println("No findings.")
		return
	}
	for _, f := range findings {
		fmt.Printf("%s:%d:%d: %s: %s\n", flag.Arg(0), f.Line, f.Column, f.Code, f.Message)
		if *prompt && f.Suggestion != "" {
			fmt.Printf("  Suggestion: %s\n", f.Suggestion)
		}
	}
	os.Exit(1)
}
