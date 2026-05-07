package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const (
	reset  = "\033[0m"
	red    = "\033[0;31m"
	green  = "\033[0;32m"
	yellow = "\033[0;33m"
	cyan   = "\033[0;36m"
	gray   = "\033[0;90m"
	bold   = "\033[1m"
	purple = "\033[0;35m"
)

var scanner = bufio.NewScanner(os.Stdin)

func readLine() string {
	if !scanner.Scan() {
		return ""
	}
	return strings.TrimSpace(scanner.Text())
}

func clearScreen() {
	fmt.Print("\033[2J\033[H")
}

func printHeader(title string) {
	fmt.Println()
	fmt.Printf("%s%s=== %s ===%s\n", bold, purple, title, reset)
	fmt.Println()
}

func pause() {
	fmt.Println()
	fmt.Printf("%sPress Enter to continue...%s\n", gray, reset)
	readLine()
}

func confirm(prompt string) bool {
	for {
		fmt.Printf("%s%s%s [y/N] ", yellow, prompt, reset)
		input := readLine()
		if input == "" {
			input = "n"
		}
		switch strings.ToLower(input) {
		case "y":
			return true
		case "n":
			return false
		default:
			fmt.Printf("%sPlease answer y or n%s\n", red, reset)
		}
	}
}

func printRecordTable(records []DNSRecord) {
	if len(records) == 0 {
		fmt.Printf("%sNo CNAME records found.%s\n", yellow, reset)
		return
	}
	fmt.Printf("%s%-4s %-22s %-42s %-6s%s\n", bold, "#", "Name", "Target", "TTL", reset)
	fmt.Printf("%s%-74s%s\n", gray,
		"──────────────────────────────────────────────────────────", reset)
	for i, r := range records {
		ttl := r.TTL
		if ttl == 0 {
			ttl = 3600
		}
		fmt.Printf("%-4d %-22s %-42s %-6d\n", i+1, r.Name, r.Data, ttl)
	}
}

func selectDomain(domains []Domain) (Domain, bool) {
	for {
		fmt.Println("Select a domain:")
		for i, d := range domains {
			fmt.Printf("  %d) %s\n", i+1, d.Domain)
		}
		fmt.Println()
		fmt.Printf("Enter choice [1-%d] (q to quit): ", len(domains))
		input := readLine()
		if input == "q" {
			return Domain{}, true
		}
		n, err := strconv.Atoi(input)
		if err != nil || n < 1 || n > len(domains) {
			fmt.Printf("%sInvalid selection%s\n", red, reset)
			continue
		}
		return domains[n-1], false
	}
}

func selectRecord(records []DNSRecord) (int, bool) {
	for {
		fmt.Printf("Record number [1-%d] (b to back): ", len(records))
		input := readLine()
		if input == "b" {
			return -1, true
		}
		n, err := strconv.Atoi(input)
		if err != nil || n < 1 || n > len(records) {
			fmt.Printf("%sInvalid selection%s\n", red, reset)
			continue
		}
		return n - 1, false
	}
}

func promptString(label, defaultValue string) string {
	if defaultValue != "" {
		fmt.Printf("%s [%s]: ", label, defaultValue)
	} else {
		fmt.Printf("%s: ", label)
	}
	input := readLine()
	if input == "" {
		return defaultValue
	}
	return input
}

func promptInt(label string, defaultVal, min int) string {
	defaultStr := strconv.Itoa(defaultVal)
	fmt.Printf("%s [%s]: ", label, defaultStr)
	input := readLine()
	if input == "" {
		return defaultStr
	}
	return input
}

func promptCredentials() (string, string) {
	printHeader("GoDaddy API Credentials")
	fmt.Println("Enter your GoDaddy API credentials.")
	fmt.Println()
	fmt.Println("Get them at: https://developer.godaddy.com/keys")
	fmt.Println()
	fmt.Print("API Key: ")
	apiKey := readLine()
	fmt.Print("API Secret: ")
	apiSecret := readLine()
	fmt.Println()
	return apiKey, apiSecret
}
