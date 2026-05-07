package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	loadEnv()
	cfg := loadConfig()

	client := NewClient(cfg.apiKey, cfg.apiSecret, cfg.baseURL)

	clearScreen()
	printHeader("GoDaddy CNAME Manager")
	fmt.Printf("Base URL: %s%s%s\n\n", gray, cfg.baseURL, reset)

	if cfg.apiKey == "" || cfg.apiSecret == "" {
		key, secret := promptCredentials()
		if key == "" || secret == "" {
			fmt.Printf("%sAPI credentials are required.%s\n", red, reset)
			os.Exit(1)
		}
		client = NewClient(key, secret, cfg.baseURL)
	}

	for {
		fmt.Printf("%sFetching domains...%s\n", cyan, reset)
		domains, err := client.GetDomains()
		if err != nil {
			fmt.Printf("%sError%s: %v\n", red, reset, err)
			if !confirm("Retry?") {
				break
			}
			continue
		}
		if len(domains) == 0 {
			fmt.Printf("%sNo domains found.%s\n", red, reset)
			break
		}

		domain, quit := selectDomain(domains)
		if quit {
			break
		}

		manageRecords(client, domain.Domain)
	}

	fmt.Printf("%sGoodbye!%s\n", gray, reset)
}

func manageRecords(client *Client, domain string) {
	for {
		clearScreen()
		printHeader(fmt.Sprintf("CNAME Records: %s", domain))

		fmt.Printf("%sFetching records...%s\n", cyan, reset)
		records, err := client.GetCNAMERecords(domain)
		if err != nil {
			fmt.Printf("%sError%s: %v\n", red, reset, err)
			pause()
			return
		}

		printRecordTable(records)

		fmt.Println()
		fmt.Printf("%sActions:%s\n", bold, reset)
		fmt.Printf("  %s[a]%s Add     %s[e]%s Edit    %s[d]%s Delete\n",
			green, reset, green, reset, green, reset)
		fmt.Printf("  %s[r]%s Refresh %s[b]%s Back    %s[q]%s Quit\n",
			green, reset, green, reset, green, reset)
		fmt.Println()
		fmt.Print("Choice: ")
		action := readLine()

		switch strings.ToLower(action) {
		case "a":
			addRecord(client, domain)
		case "e":
			editRecord(client, domain, records)
		case "d":
			deleteRecord(client, domain, records)
		case "r":
			continue
		case "b":
			return
		case "q":
			fmt.Printf("%sGoodbye!%s\n", gray, reset)
			os.Exit(0)
		default:
			fmt.Printf("%sInvalid choice%s\n", red, reset)
			pause()
		}
	}
}

func addRecord(client *Client, domain string) {
	clearScreen()
	printHeader("Add CNAME Record")

	name := promptString("Subdomain (e.g., www)", "")
	if name == "" {
		fmt.Printf("%sName is required%s\n", red, reset)
		pause()
		return
	}
	data := promptString("Target (e.g., example.github.io)", "")
	if data == "" {
		fmt.Printf("%sTarget is required%s\n", red, reset)
		pause()
		return
	}

	ttlStr := promptInt("TTL", 3600, 600)
	ttl, _ := strconv.Atoi(ttlStr)
	if ttl < 600 {
		ttl = 600
	}

	record := DNSRecord{
		Type: "CNAME",
		Name: name,
		Data: data,
		TTL:  ttl,
	}

	fmt.Printf("%sAdding record...%s\n", cyan, reset)
	if err := client.AddCNAMERecord(domain, record); err != nil {
		fmt.Printf("%sError%s: %v\n", red, reset, err)
	} else {
		fmt.Printf("%sRecord added successfully%s\n", green, reset)
	}
	pause()
}

func editRecord(client *Client, domain string, records []DNSRecord) {
	if len(records) == 0 {
		fmt.Printf("%sNo records to edit%s\n", red, reset)
		pause()
		return
	}

	clearScreen()
	printHeader("Edit CNAME Record")
	printRecordTable(records)
	fmt.Println()

	idx, back := selectRecord(records)
	if back {
		return
	}

	r := records[idx]
	ttl := r.TTL
	if ttl == 0 {
		ttl = 3600
	}

	fmt.Println()
	fmt.Printf("Editing: %s%s%s → %s%s%s (TTL: %d)\n",
		bold, r.Name, reset, bold, r.Data, reset, ttl)
	fmt.Printf("%s(Press Enter to keep current value)%s\n", gray, reset)
	fmt.Println()

	name := promptString("Subdomain", r.Name)
	data := promptString("Target", r.Data)
	ttlStr := promptInt("TTL", ttl, 600)
	newTTL, _ := strconv.Atoi(ttlStr)
	if newTTL < 600 {
		newTTL = 600
	}

	record := DNSRecord{
		Type: "CNAME",
		Name: name,
		Data: data,
		TTL:  newTTL,
	}

	fmt.Printf("%sUpdating record...%s\n", cyan, reset)
	if err := client.AddCNAMERecord(domain, record); err != nil {
		fmt.Printf("%sError%s: %v\n", red, reset, err)
	} else {
		fmt.Printf("%sRecord updated successfully%s\n", green, reset)
	}
	pause()
}

func deleteRecord(client *Client, domain string, records []DNSRecord) {
	if len(records) == 0 {
		fmt.Printf("%sNo records to delete%s\n", red, reset)
		pause()
		return
	}

	clearScreen()
	printHeader("Delete CNAME Record")
	printRecordTable(records)
	fmt.Println()

	idx, back := selectRecord(records)
	if back {
		return
	}

	r := records[idx]
	fmt.Println()
	fmt.Printf("Record: %s%s%s → %s%s%s\n",
		bold, r.Name, reset, bold, r.Data, reset)

	if !confirm("Delete this record?") {
		fmt.Printf("%sCancelled.%s\n", gray, reset)
		pause()
		return
	}

	fmt.Printf("%sDeleting record...%s\n", cyan, reset)
	if err := client.DeleteCNAMERecord(domain, r.Name); err != nil {
		fmt.Printf("%sError%s: %v\n", red, reset, err)
	} else {
		fmt.Printf("%sRecord deleted successfully%s\n", green, reset)
	}
	pause()
}
