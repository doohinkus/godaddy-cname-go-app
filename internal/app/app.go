package app

import (
	"fmt"
	"os"
	"strconv"

	"godaddy-cname/internal/api"
	"godaddy-cname/internal/config"
	"godaddy-cname/internal/ui"
)

func Run() {
	config.LoadEnv()
	cfg := config.Load()

	client := api.NewClient(cfg.APIKey, cfg.APISecret, cfg.BaseURL)

	ui.ClearScreen()
	ui.PrintHeader("GoDaddy CNAME Manager")
	ui.PrintBaseURL(cfg.BaseURL)

	if cfg.APIKey == "" || cfg.APISecret == "" {
		key, secret := ui.PromptCredentials()
		if key == "" || secret == "" {
			ui.PrintError("API credentials are required.")
			os.Exit(1)
		}
		client = api.NewClient(key, secret, cfg.BaseURL)
	}

	for {
		ui.PrintInfo("Fetching domains...")
		domains, err := client.GetDomains()
		if err != nil {
			ui.PrintError(err.Error())
			if !ui.Confirm("Retry?") {
				break
			}
			continue
		}
		if len(domains) == 0 {
			ui.PrintRetry()
			break
		}

		domain, quit := ui.SelectDomain(domains)
		if quit {
			break
		}

		manageRecords(client, domain.Domain)
	}

	ui.PrintGoodbye()
}

func manageRecords(client *api.Client, domain string) {
	for {
		ui.ClearScreen()
		ui.PrintHeader(fmt.Sprintf("CNAME Records: %s", domain))

		ui.PrintInfo("Fetching records...")
		records, err := client.GetCNAMERecords(domain)
		if err != nil {
			ui.PrintError(err.Error())
			ui.PrintPause()
			return
		}

		ui.PrintRecordTable(records)

		fmt.Println()
		fmt.Printf("%sActions:%s\n\n", ui.Bold, ui.Reset)
		fmt.Printf("  %s[a]%s Add     %s[e]%s Edit    %s[d]%s Delete\n",
			ui.Green, ui.Reset, ui.Green, ui.Reset, ui.Green, ui.Reset)
		fmt.Printf("  %s[r]%s Refresh %s[b]%s Back    %s[q]%s Quit\n",
			ui.Green, ui.Reset, ui.Green, ui.Reset, ui.Green, ui.Reset)
		fmt.Println()
		fmt.Print("Choice: ")

		action := ui.ReadLine()

		switch action {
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
			ui.PrintGoodbye()
			os.Exit(0)
		default:
			ui.PrintInvalidChoice()
			ui.PrintPause()
		}
	}
}

func addRecord(client *api.Client, domain string) {
	ui.ClearScreen()
	ui.PrintHeader("Add CNAME Record")

	name := ui.PromptString("Subdomain (e.g., www)", "")
	if name == "" {
		ui.PrintRequired("Name")
		ui.PrintPause()
		return
	}
	data := ui.PromptString("Target (e.g., example.github.io)", "")
	if data == "" {
		ui.PrintRequired("Target")
		ui.PrintPause()
		return
	}

	ttlStr := ui.PromptInt("TTL", 3600, 600)
	ttl, _ := strconv.Atoi(ttlStr)
	if ttl < 600 {
		ttl = 600
	}

	record := api.DNSRecord{
		Type: "CNAME",
		Name: name,
		Data: data,
		TTL:  ttl,
	}

	ui.PrintInfo("Adding record...")
	if err := client.AddCNAMERecord(domain, record); err != nil {
		ui.PrintError(err.Error())
	} else {
		ui.PrintSuccess("Record added successfully")
	}
	ui.PrintPause()
}

func editRecord(client *api.Client, domain string, records []api.DNSRecord) {
	if len(records) == 0 {
		ui.PrintRequired("No records to edit")
		ui.PrintPause()
		return
	}

	ui.ClearScreen()
	ui.PrintHeader("Edit CNAME Record")
	ui.PrintRecordTable(records)
	fmt.Println()

	idx, back := ui.SelectRecord(records)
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
		ui.Bold, r.Name, ui.Reset, ui.Bold, r.Data, ui.Reset, ttl)
	fmt.Printf("%s(Press Enter to keep current value)%s\n", ui.Gray, ui.Reset)
	fmt.Println()

	name := ui.PromptString("Subdomain", r.Name)
	data := ui.PromptString("Target", r.Data)
	ttlStr := ui.PromptInt("TTL", ttl, 600)
	newTTL, _ := strconv.Atoi(ttlStr)
	if newTTL < 600 {
		newTTL = 600
	}

	record := api.DNSRecord{
		Type: "CNAME",
		Name: name,
		Data: data,
		TTL:  newTTL,
	}

	ui.PrintInfo("Updating record...")
	if err := client.AddCNAMERecord(domain, record); err != nil {
		ui.PrintError(err.Error())
	} else {
		ui.PrintSuccess("Record updated successfully")
	}
	ui.PrintPause()
}

func deleteRecord(client *api.Client, domain string, records []api.DNSRecord) {
	if len(records) == 0 {
		ui.PrintRequired("No records to delete")
		ui.PrintPause()
		return
	}

	ui.ClearScreen()
	ui.PrintHeader("Delete CNAME Record")
	ui.PrintRecordTable(records)
	fmt.Println()

	idx, back := ui.SelectRecord(records)
	if back {
		return
	}

	r := records[idx]
	fmt.Println()
	fmt.Printf("Record: %s%s%s → %s%s%s\n",
		ui.Bold, r.Name, ui.Reset, ui.Bold, r.Data, ui.Reset)

	if !ui.Confirm("Delete this record?") {
		ui.PrintCancelled()
		ui.PrintPause()
		return
	}

	ui.PrintInfo("Deleting record...")
	if err := client.DeleteCNAMERecord(domain, r.Name); err != nil {
		ui.PrintError(err.Error())
	} else {
		ui.PrintSuccess("Record deleted successfully")
	}
	ui.PrintPause()
}
