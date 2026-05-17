package main

import (
	"encoding/json"
	"flag"
	"log"
	"os"
)

type configJSON struct {
	STRIPE_API_KEY       string `json:"STRIPE_API_KEY"`
	STRIPE_ALLOW_CREATE  string `json:"STRIPE_ALLOW_CREATE"`
	STRIPE_ALLOW_REFUND  string `json:"STRIPE_ALLOW_REFUND"`
	STRIPE_ALLOW_CANCEL  string `json:"STRIPE_ALLOW_CANCEL"`
}

func main() {
	configStr := flag.String("config", "", "JSON string with Stripe settings (overrides env vars)")
	flag.Parse()

	if *configStr != "" {
		var cfg configJSON
		if err := json.Unmarshal([]byte(*configStr), &cfg); err != nil {
			log.Fatalf("Failed to parse --config JSON: %v", err)
		}
		setIfNotEnv := func(key, val string) {
			if val != "" && os.Getenv(key) == "" {
				os.Setenv(key, val)
			}
		}
		setIfNotEnv("STRIPE_API_KEY", cfg.STRIPE_API_KEY)
		setIfNotEnv("STRIPE_ALLOW_CREATE", cfg.STRIPE_ALLOW_CREATE)
		setIfNotEnv("STRIPE_ALLOW_REFUND", cfg.STRIPE_ALLOW_REFUND)
		setIfNotEnv("STRIPE_ALLOW_CANCEL", cfg.STRIPE_ALLOW_CANCEL)
	}

	log.Println("Starting Oido Stripe MCP Server v1.0.0...")
	RunMCPServer()
}
