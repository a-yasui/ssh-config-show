package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"sconf/config"
)

func main() {
	verbose := flag.Bool("verbose", false, "Show detailed configuration")
	flag.Parse()

	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting home directory: %v\n", err)
		os.Exit(1)
	}

	// Default to ~/.ssh/config
	configFile := filepath.Join(home, ".ssh", "config")
	
	// If user provided an argument, use that (optional feature, not explicitly requested but good practice)
	if flag.NArg() > 0 {
		configFile = flag.Arg(0)
	}

	blocks, err := config.Parse(configFile)
	if err != nil {
		// If file doesn't exist, just exit silently or print error?
		// Standard tools usually complain if config is missing.
		// If it's the default file and it's missing, maybe just silent?
		// But here we want to see output.
		if !os.IsNotExist(err) {
			fmt.Fprintf(os.Stderr, "Error parsing config: %v\n", err)
		}
		return
	}

	for _, b := range blocks {
		// Format path to be relative to home if possible for display
		displayPath := b.FilePath
		if strings.HasPrefix(displayPath, home) {
			displayPath = "~" + displayPath[len(home):]
		}
		
		// If it's a Match block, label it Match? User example only showed Host.
		// But logic should be similar.
		prefix := "Host"
		if b.IsMatch {
			prefix = "Match"
		}

		if *verbose {
			// Construct options string
			var opts []string
			for _, o := range b.Options {
				opts = append(opts, fmt.Sprintf("%s: %s", o.Key, o.Value))
			}
			
			// Output format: file : Host pattern Key: Value ...
			fmt.Printf("%s : %s %s %s\n", displayPath, prefix, strings.Join(b.Patterns, " "), strings.Join(opts, " "))
		} else {
			// output format: file : Host pattern
			fmt.Printf("%s : %s %s\n", displayPath, prefix, strings.Join(b.Patterns, " "))
		}
	}
}
