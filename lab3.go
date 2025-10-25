package main

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type Route struct {
	Start      string  `json:"sakuma_pietura"`
	End        string  `json:"gala_pietura"`
	Weekday    string  `json:"nedelas_diena"`
	Time       string  `json:"laiks"`
	TicketCost float64 `json:"biletes_cena"`
}

func main() {
	filename := "db.csv"
	routes, errors := readCSV(filename)

	// Write valid and invalid data to files
	saveJSON("bus.json", routes)
	saveErrors("err.txt", errors)

	fmt.Println("result")

	// Command loop
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("\nIevadiet komandu (print, find, json, error, exit): ")
		cmd, _ := reader.ReadString('\n')
		cmd = strings.TrimSpace(cmd)

		switch cmd {
		case "print":
			fmt.Print("Ievadiet sākuma vai gala pieturu: ")
			query, _ := reader.ReadString('\n')
			query = strings.TrimSpace(query)
			printRoutes(routes, query)

		case "find":
			fmt.Print("Ievadiet nedēļas dienu (Pr, Ot, Tr, Ce, Pt, St, Sv): ")
			day, _ := reader.ReadString('\n')
			day = strings.TrimSpace(day)
			findRoutes(routes, day)

		case "json":
			printJSON("bus.json")

		case "error":
			printFile("err.txt")

		case "exit":
			fmt.Println("Programma pabeigta.")
			return

		default:
			fmt.Println("Nezināma komanda.")
		}
	}
}

// ===================== FUNCTIONS =====================

// Reads db.csv and returns valid and invalid lines
func readCSV(filename string) ([]Route, []string) {
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("Nevar atvērt failu:", err)
		os.Exit(1)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.Comma = ','  // comma-separated
	reader.FieldsPerRecord = -1 // flexible

	var routes []Route
	var errors []string

	lines, _ := reader.ReadAll()

	for _, line := range lines {
		// Ignore empty or short lines
		if len(line) < 5 {
			lineStr := strings.Join(line, ",")
			if strings.TrimSpace(lineStr) != "" {
				errors = append(errors, lineStr)
			}
			continue
		}

		start := strings.TrimSpace(line[0])
		end := strings.TrimSpace(line[1])
		day := strings.TrimSpace(line[2])
		time := strings.TrimSpace(line[3])
		price := strings.TrimSpace(line[4])

		if start == "" || end == "" || day == "" || time == "" || price == "" {
			errors = append(errors, strings.Join(line, ","))
			continue
		}

		var cost float64
		_, err := fmt.Sscanf(price, "%f", &cost)
		if err != nil {
			errors = append(errors, strings.Join(line, ","))
			continue
		}

		route := Route{
			Start:      start,
			End:        end,
			Weekday:    day,
			Time:       time,
			TicketCost: cost,
		}
		routes = append(routes, route)
	}
	return routes, errors
}

// Save routes to bus.json
func saveJSON(filename string, data []Route) {
	file, _ := os.Create(filename)
	defer file.Close()
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	encoder.Encode(data)
}

// Save invalid lines to err.txt
func saveErrors(filename string, errors []string) {
	file, _ := os.Create(filename)
	defer file.Close()
	for _, e := range errors {
		file.WriteString(e + "\n")
	}
}

// Print all routes with matching start or end stop
func printRoutes(routes []Route, query string) {
	fmt.Println("result")
	for _, r := range routes {
		if strings.EqualFold(r.Start, query) || strings.EqualFold(r.End, query) {
			fmt.Printf("%s %s %s %s %.2f\n", r.Start, r.End, r.Weekday, r.Time, r.TicketCost)
		}
	}
}

// Print all routes by weekday
func findRoutes(routes []Route, day string) {
	fmt.Println("result")
	for _, r := range routes {
		if strings.EqualFold(r.Weekday, day) {
			fmt.Printf("%s %s %s %s %.2f\n", r.Start, r.End, r.Weekday, r.Time, r.TicketCost)
		}
	}
}

// Print JSON file
func printJSON(filename string) {
	fmt.Println("result")
	data, err := os.ReadFile(filename)
	if err == nil {
		fmt.Println(string(data))
	} else {
		fmt.Println("Nevar nolasīt bus.json")
	}
}

// Print err.txt file
func printFile(filename string) {
	fmt.Println("result")
	data, err := os.ReadFile(filename)
	if err == nil {
		fmt.Println(string(data))
	} else {
		fmt.Println("Nevar nolasīt err.txt")
	}
}
