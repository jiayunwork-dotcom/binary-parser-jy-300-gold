package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"binary-parser/internal/format"
	"binary-parser/internal/index"
	"binary-parser/internal/tree"
)

func usage(w io.Writer) {
	fmt.Fprintln(w, "usage:")
	fmt.Fprintln(w, "  binary-parser parse <file> [--format text|json] [--tree]")
}

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	if len(args) < 2 || args[0] != "parse" {
		usage(stderr)
		return fmt.Errorf("missing command")
	}
	path := args[1]
	formatStr, treeFlag := "text", false
	for i := 2; i < len(args); i++ {
		switch args[i] {
		case "--format":
			if i+1 < len(args) {
				formatStr = args[i+1]
				i++
			}
		case "--tree":
			treeFlag = true
		}
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	c, err := format.Parse(f)
	if err != nil {
		return err
	}
	if treeFlag {
		fmt.Fprint(stdout, tree.Render(c))
		return nil
	}
	if formatStr == "json" {
		return json.NewEncoder(stdout).Encode(summary(c))
	}
	fmt.Fprintf(stdout, "version=%d records=%d\n", c.Header.Version, c.Header.Count)
	return nil
}

func summary(c *format.Container) map[string]any {
	m := map[string]any{"version": c.Header.Version, "records": len(c.Records)}
	idx := index.Build(c)
	byType := map[string]int{}
	for t, list := range idx.ByType {
		byType[fmt.Sprintf("%d", t)] = len(list)
	}
	m["byType"] = byType
	return m
}
