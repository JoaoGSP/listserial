package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"

	"go.bug.st/serial"
)

func main() {
	// Flags
	verbose := flag.Bool("verbose", false, "Show detailed information about each port")
	jsonOutput := flag.Bool("json", false, "Show output in JSON format")
	flag.Parse()

	// Listing serial ports
	ports, err := serial.GetPortsList()
	if err != nil {
		log.Fatalf("Error listing serial ports: %v\n", err)
	}

	if len(ports) == 0 {
		fmt.Println("No serial ports found.")
		return
	}

	// JSON output
	if *jsonOutput {
		output, err := json.MarshalIndent(ports, "", "  ")
		if err != nil {
			log.Fatalf("Error converting to JSON: %v\n", err)
		}
		os.Stdout.Write(output)
		fmt.Println()
		return
	}

	// Standard output
	fmt.Println("Available serial ports:")
	for _, port := range ports {
		if *verbose {
			fmt.Printf(" - %s (details not implemented in this example)\n", port)
		} else {
			fmt.Printf(" - %s\n", port)
		}
	}
}