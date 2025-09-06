package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"dateline"
)

func main() {
	var (
		removeDate = flag.Bool("remove", false, "Remove the parsed date from the input string")
		jsonOutput = flag.Bool("json", false, "Output results in JSON format")
		findAll    = flag.Bool("all", false, "Find all dates in the input")
		verbose    = flag.Bool("v", false, "Verbose output")
		help       = flag.Bool("h", false, "Show help")
	)
	
	flag.Parse()
	
	if *help {
		printHelp()
		return
	}
	
	scanner := bufio.NewScanner(os.Stdin)
	
	fmt.Fprintf(os.Stderr, "Dateline Parser - Enter text containing dates (Ctrl+D to exit):\n")
	
	for scanner.Scan() {
		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}
		
		if *findAll {
			results, err := dateline.FindAllDates(input)
			if err != nil {
				if *jsonOutput {
					output := map[string]interface{}{
						"error": err.Error(),
						"input": input,
					}
					jsonBytes, _ := json.MarshalIndent(output, "", "  ")
					fmt.Println(string(jsonBytes))
				} else {
					fmt.Printf("Error: %v\n", err)
				}
				continue
			}
			
			if *jsonOutput {
				var outputs []map[string]interface{}
				for _, result := range results {
					output := map[string]interface{}{
						"time":           result.Time.Format("2006-01-02T15:04:05Z07:00"),
						"unix":           result.Time.Unix(),
						"format":         result.Format,
						"parsed_string":  result.ParsedString,
						"start_index":    result.StartIndex,
						"end_index":      result.EndIndex,
					}
					outputs = append(outputs, output)
				}
				jsonBytes, _ := json.MarshalIndent(outputs, "", "  ")
				fmt.Println(string(jsonBytes))
			} else {
				fmt.Printf("Found %d date(s):\n", len(results))
				for i, result := range results {
					fmt.Printf("  [%d] Time: %s\n", i+1, result.Time.Format("2006-01-02 15:04:05 MST"))
					fmt.Printf("      Parsed: '%s'\n", result.ParsedString)
					fmt.Printf("      Position: [%d:%d]\n", result.StartIndex, result.EndIndex)
					if *verbose {
						fmt.Printf("      Format: %s\n", result.Format)
						fmt.Printf("      Unix: %d\n", result.Time.Unix())
					}
				}
			}
		} else {
			result, err := dateline.Parse(input, *removeDate)
			if err != nil {
				if *jsonOutput {
					output := map[string]interface{}{
						"error": err.Error(),
						"input": input,
					}
					jsonBytes, _ := json.MarshalIndent(output, "", "  ")
					fmt.Println(string(jsonBytes))
				} else {
					fmt.Printf("Error: %v\n", err)
				}
				continue
			}
			
			if *jsonOutput {
				output := map[string]interface{}{
					"time":           result.Time.Format("2006-01-02T15:04:05Z07:00"),
					"unix":           result.Time.Unix(),
					"format":         result.Format,
					"original":       result.OriginalText,
					"parsed_string":  result.ParsedString,
					"start_index":    result.StartIndex,
					"end_index":      result.EndIndex,
					"string_without": result.StringWithout,
				}
				jsonBytes, _ := json.MarshalIndent(output, "", "  ")
				fmt.Println(string(jsonBytes))
			} else {
				fmt.Printf("\nParsed Date/Time:\n")
				fmt.Printf("  Time: %s\n", result.Time.Format("2006-01-02 15:04:05 MST"))
				fmt.Printf("  Unix: %d\n", result.Time.Unix())
				fmt.Printf("  Parsed: '%s'\n", result.ParsedString)
				if result.StartIndex > 0 || result.EndIndex > 0 {
					fmt.Printf("  Position: [%d:%d]\n", result.StartIndex, result.EndIndex)
				}
				if *removeDate && result.StringWithout != result.OriginalText {
					fmt.Printf("  Without date: '%s'\n", result.StringWithout)
				}
				if *verbose {
					fmt.Printf("  Format: %s\n", result.Format)
					fmt.Printf("  ISO 8601: %s\n", result.Time.Format("2006-01-02T15:04:05Z07:00"))
					fmt.Printf("  RFC3339: %s\n", result.Time.Format("2006-01-02T15:04:05Z07:00"))
				}
			}
		}
	}
	
	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
		os.Exit(1)
	}
}

func printHelp() {
	fmt.Println("Dateline Parser - Comprehensive date/time parsing tool")
	fmt.Println()
	fmt.Println("Usage: dateline [options]")
	fmt.Println()
	fmt.Println("Reads text from STDIN and parses dates/times from it.")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("  -remove    Remove the parsed date from the input string")
	fmt.Println("  -json      Output results in JSON format")
	fmt.Println("  -all       Find all dates in the input (not just the first)")
	fmt.Println("  -v         Verbose output (show additional details)")
	fmt.Println("  -h         Show this help message")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  echo 'Meeting on 2024-03-15 at 2:30 PM' | dateline")
	fmt.Println("  echo 'The file was created on March 15, 2024' | dateline -remove")
	fmt.Println("  echo 'From 2024-01-01 to 2024-12-31' | dateline -all")
	fmt.Println("  echo 'Timestamp: 1710510645' | dateline -json")
	fmt.Println()
	fmt.Println("Supported formats include:")
	fmt.Println("  - ISO 8601 (2024-03-15T14:30:45Z)")
	fmt.Println("  - RFC formats (Fri, 15 Mar 2024 14:30:45 GMT)")
	fmt.Println("  - American (03/15/2024, March 15, 2024)")
	fmt.Println("  - European (15/03/2024, 15 March 2024)")
	fmt.Println("  - Unix timestamps (1710510645)")
	fmt.Println("  - Relative dates (today, yesterday, 2 days ago)")
	fmt.Println("  - And many more...")
}