package main

import (
	"context"
	"encoding/json"
	"log"
	"net/url"
	"os"

	finance "github.com/your-org/hithink-finance-go"
)

func main() {
	client, err := finance.NewFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	resp, err := client.AShare.PricesSnapshot(ctx, url.Values{
		"thscodes": {"600519.SH,000001.SZ"},
	})
	if err != nil {
		log.Fatal(err)
	}

	// Keep fields not yet modeled by this SDK; map-based decoding is useful for exploration.
	var data map[string]any
	if err := resp.Decode(&data); err != nil {
		log.Fatal(err)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(data); err != nil {
		log.Fatal(err)
	}
}
