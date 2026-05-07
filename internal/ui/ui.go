package ui

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"godaddy-cname/internal/api"
)

const (
	Reset  = "\033[0m"
	Red    = "\033[0;31m"
	Green  = "\033[0;32m"
	Yellow = "\033[0;33m"
	Cyan   = "\033[0;36m"
	Gray   = "\033[0;90m"
	Bold   = "\033[1m"
	Purple = "\033[0;35m"
)

var scanner = bufio.NewScanner(os.Stdin)

func ReadLine() string {
	if !scanner.Scan() {
		return ""
	}
	return strings.TrimSpace(scanner.Text())
}

func ClearScreen() {
	fmt.Print("\033[2J\033[H")
}

func PrintHeader(title string) {
	fmt.Println()
	fmt.Printf("%s%s=== %s ===%s\n", Bold, Purple, title, Reset)
	fmt.Println()
}

func PrintBaseURL(url string) {
	fmt.Printf("Base URL: %s%s%s\n\n", Gray, url, Reset)
}

func PrintPause() {
	fmt.Println()
	fmt.Printf("%sPress Enter to continue...%s\n", Gray, Reset)
	ReadLine()
}

func PrintError(msg string) {
	fmt.Printf("%sError%s: %s\n", Red, Reset, msg)
}

func PrintSuccess(msg string) {
	fmt.Printf("%s%s%s\n", Green, msg, Reset)
}

func PrintInfo(msg string) {
	fmt.Printf("%s%s%s\n", Cyan, msg, Reset)
}

func PrintGoodbye() {
	fmt.Printf("%sGoodbye!%s\n", Gray, Reset)
}

func PrintInvalidChoice() {
	fmt.Printf("%sInvalid choice%s\n", Red, Reset)
}

func PrintRequired(field string) {
	fmt.Printf("%s%s is required%s\n", Red, field, Reset)
}

func PrintCancelled() {
	fmt.Printf("%sCancelled.%s\n", Gray, Reset)
}

func PrintRetry() {
	fmt.Printf("%sNo domains found.%s\n", Yellow, Reset)
}

func Confirm(prompt string) bool {
	for {
		fmt.Printf("%s%s%s [y/N] ", Yellow, prompt, Reset)
		input := ReadLine()
		if input == "" {
			input = "n"
		}
		switch strings.ToLower(input) {
		case "y":
			return true
		case "n":
			return false
		default:
			fmt.Printf("%sPlease answer y or n%s\n", Red, Reset)
		}
	}
}

func PromptString(label, defaultValue string) string {
	if defaultValue != "" {
		fmt.Printf("%s [%s]: ", label, defaultValue)
	} else {
		fmt.Printf("%s: ", label)
	}
	input := ReadLine()
	if input == "" {
		return defaultValue
	}
	return input
}

func PromptInt(label string, defaultVal, min int) string {
	defaultStr := strconv.Itoa(defaultVal)
	fmt.Printf("%s [%s]: ", label, defaultStr)
	input := ReadLine()
	if input == "" {
		return defaultStr
	}
	return input
}

func PromptCredentials() (string, string) {
	PrintHeader("GoDaddy API Credentials")
	fmt.Println("Enter your GoDaddy API credentials.")
	fmt.Println()
	fmt.Println("Get them at: https://developer.godaddy.com/keys")
	fmt.Println()
	fmt.Print("API Key: ")
	apiKey := ReadLine()
	fmt.Print("API Secret: ")
	apiSecret := ReadLine()
	fmt.Println()
	return apiKey, apiSecret
}

func SelectDomain(domains []api.Domain) (api.Domain, bool) {
	for {
		fmt.Println("Select a domain:")
		for i, d := range domains {
			fmt.Printf("  %d) %s\n", i+1, d.Domain)
		}
		fmt.Println()
		fmt.Printf("Enter choice [1-%d] (q to quit): ", len(domains))
		input := ReadLine()
		if input == "q" {
			return api.Domain{}, true
		}
		n, err := strconv.Atoi(input)
		if err != nil || n < 1 || n > len(domains) {
			fmt.Printf("%sInvalid selection%s\n", Red, Reset)
			continue
		}
		return domains[n-1], false
	}
}

func SelectRecord(records []api.DNSRecord) (int, bool) {
	for {
		fmt.Printf("Record number [1-%d] (b to back): ", len(records))
		input := ReadLine()
		if input == "b" {
			return -1, true
		}
		n, err := strconv.Atoi(input)
		if err != nil || n < 1 || n > len(records) {
			fmt.Printf("%sInvalid selection%s\n", Red, Reset)
			continue
		}
		return n - 1, false
	}
}

func PrintRecordTable(records []api.DNSRecord) {
	if len(records) == 0 {
		fmt.Printf("%sNo CNAME records found.%s\n", Yellow, Reset)
		return
	}
	fmt.Printf("%s%-4s %-22s %-42s %-6s%s\n",
		Bold, "#", "Name", "Target", "TTL", Reset)
	fmt.Printf("%s%-74s%s\n", Gray,
		"──────────────────────────────────────────────────────────", Reset)
	for i, r := range records {
		ttl := r.TTL
		if ttl == 0 {
			ttl = 3600
		}
		fmt.Printf("%-4d %-22s %-42s %-6d\n", i+1, r.Name, r.Data, ttl)
	}
}
