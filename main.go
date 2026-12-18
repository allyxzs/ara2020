package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func printJSON(v any) {
	b, _ := json.MarshalIndent(v, "", " ")
	fmt.Println(string(b))
}

func main() {
	args := os.Args[1:]
	for i, a := range args {
		if a == "--lang" {
			if i+1 >= len(args) || (args[i+1] != "en" && args[i+1] != "pt" && args[i+1] != "es") {
				fmt.Fprintln(os.Stderr, "invalid --lang"); os.Exit(2)
			}
			args = append(args[:i], args[i+2:]...)
			break
		}
	}
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" {
		fmt.Println("usage: ara2020 demo|plan <items.json>|grafico [path]|serve|--version [--lang en|pt|es]")
		return
	}
	switch args[0] {
	case "--version":
		fmt.Println("ara2020 " + Version)
	case "demo":
		printJSON(Demo())
	case "plan":
		if len(args) < 2 { fmt.Fprintln(os.Stderr, "missing file"); os.Exit(2) }
		data, err := os.ReadFile(args[1])
		if err != nil { fmt.Fprintln(os.Stderr, "error:", err); os.Exit(1) }
		var payload struct { Items []map[string]any `json:"items"` }
		if err := json.Unmarshal(data, &payload); err != nil { fmt.Fprintln(os.Stderr, "error:", err); os.Exit(1) }
		res, err := Analyze(payload.Items)
		if err != nil { fmt.Fprintln(os.Stderr, "error:", err); os.Exit(1) }
		printJSON(res)
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(Grafico()), 0644); err != nil { fmt.Fprintln(os.Stderr, "error:", err); os.Exit(1) }
		} else { fmt.Print(Grafico()) }
	case "serve":
		if err := Serve(); err != nil { fmt.Fprintln(os.Stderr, "error:", err); os.Exit(1) }
	default:
		fmt.Fprintln(os.Stderr, "unknown command:", args[0]); os.Exit(2)
	}
}
