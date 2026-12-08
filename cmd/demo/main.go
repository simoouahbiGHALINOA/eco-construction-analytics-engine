package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-construction-analytics-engine/internal/analyticsengine"
)

func main() {
	result, err := analyticsengine.Execute([]analyticsengine.Command{
		{ID: "primary", Action: "progress-entry", Priority: 5},
		{ID: "secondary", Action: "progress-entry", Priority: 2},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Construction operations: %v\n", result.Accepted)
}
