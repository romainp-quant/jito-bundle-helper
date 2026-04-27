// Minimal end-to-end example: build a one-transaction bundle and submit it.
//
// Run with:
//
//	go run ./examples/basic
//
// This example does NOT sign transactions. Replace the placeholder with a real
// base58-encoded signed transaction from your favorite Solana SDK
// (solana-go, anchor-go, etc.).
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	jito "github.com/romainp-quant/jito-bundle-helper"
)

func main() {
	// Replace this with a real signed transaction encoded as base58.
	// For demo purposes, this string will be rejected by the block engine.
	const placeholderSignedTx = "REPLACE_WITH_BASE58_SIGNED_TRANSACTION"

	leader := jito.LeaderInfo{
		Identity: "ExampleLeaderIdentityPublicKey",
		Slot:     250_000_000,
	}

	tipAccount, err := jito.SelectTipAccountForLeader(leader)
	if err != nil {
		log.Fatalf("select tip account: %v", err)
	}
	fmt.Printf("Selected tip account for leader %s: %s\n", leader.Identity, tipAccount)
	fmt.Printf("Your transaction must include a transfer of the tip amount to this account.\n\n")

	client := jito.NewClient("")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	uuid, err := client.SubmitBundle(ctx, []string{placeholderSignedTx})
	if err != nil {
		fmt.Printf("Submission failed (expected with placeholder data): %v\n", err)
		return
	}
	fmt.Printf("Bundle submitted: %s\n", uuid)
}
