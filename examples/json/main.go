package main

import (
	"context"
	"fmt"
	"log"

	"github.com/ohspotted/ohspotted-go"
)

func main() {
	client, err := ohspotted.NewClient("", nil) // reads OHSPOTTED_API_KEY
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	response, err := client.AddTarget(ctx, &ohspotted.AddTargetParams{URL: "https://www.linkedin.com/company/linkedin"})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(response.Body))
}
