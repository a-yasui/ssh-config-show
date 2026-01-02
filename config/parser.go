package config

import (
	"bufio"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"strings"
)

type Option struct {
	Key   string
	Value string
}

type HostBlock struct {
	FilePath string
	Patterns []string // Values after "Host"
	Options  []Option
	IsMatch  bool     // If true, it was a "Match" block, not "Host"
}

// Parse reads the ssh config at path and returns a list of HostBlocks.
// It handles "Include" directives.
func Parse(path string) ([]HostBlock, error) {
	path = expandPath(path)
	
	files, err := filepath.Glob(path)
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		// If no files match, check if it was a direct file request that failed
		if !strings.Contains(path, "*") {
			if _, err := os.Stat(path); err != nil {
				return nil, err
			}
		}
		return nil, nil
	}

	var blocks []HostBlock

	for _, fpath := range files {
		bs, err := parseFile(fpath)
		if err != nil {
			return nil, err
		}
		blocks = append(blocks, bs...)
	}

	return blocks, nil
}

func parseFile(path string) ([]HostBlock, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var blocks []HostBlock
	var currentBlock *HostBlock

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.Fields(line)
		if len(parts) == 0 {
			continue
		}

		key := parts[0]
		// Remove trailing colon from key if present
		if strings.HasSuffix(key, ":") {
			key = strings.TrimSuffix(key, ":")
		}
		// Case insensitive check for keywords
		lkey := strings.ToLower(key)

		if lkey == "include" {
			// Handle Include
			if len(parts) < 2 {
				continue
			}
			incPattern := parts[1]
			// Handle paths relative to the directory containing the configuration file
			incPath := incPattern
			if !filepath.IsAbs(incPath) && !strings.HasPrefix(incPath, "~") {
				incPath = filepath.Join(filepath.Dir(path), incPath)
			}

			includedBlocks, err := Parse(incPath)
			if err != nil {
				// Warn but continue
				fmt.Fprintf(os.Stderr, "Warning: failed to include %s: %v\n", incPath, err)
			} else {
				blocks = append(blocks, includedBlocks...)
			}
			continue
		}

		if lkey == "host" || lkey == "match" {
			// Save previous block if exists
			if currentBlock != nil {
				blocks = append(blocks, *currentBlock)
			}
			// Start new block
			currentBlock = &HostBlock{
				FilePath: path,
				Patterns: parts[1:],
				IsMatch:  (lkey == "match"),
			}
			continue
		}

		// It's an option. 
		if currentBlock != nil {
			val := strings.Join(parts[1:], " ")
			currentBlock.Options = append(currentBlock.Options, Option{
				Key:   key,
				Value: val,
			})
		}
	}

	if currentBlock != nil {
		blocks = append(blocks, *currentBlock)
	}

	return blocks, scanner.Err()
}

func expandPath(path string) string {
	if strings.HasPrefix(path, "~/") {
		usr, _ := user.Current()
		dir := usr.HomeDir
		return filepath.Join(dir, path[2:])
	}
	return path
}
