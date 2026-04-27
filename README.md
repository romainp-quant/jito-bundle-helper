# jito-bundle-helper

Go wrapper for Jito bundle submission with leader-aware tip account selection.

## What it does

- Submits up to 5 base58-encoded signed transactions atomically as a Jito bundle
- Selects the tip account deterministically based on the upcoming slot leader
- Falls back to uniform random selection when no leader info is available
- Returns the bundle UUID for downstream landing-rate monitoring

## What it does not do

- Does not sign transactions. You provide already-signed transactions in base58.
- Does not monitor landing rate. Track the returned UUID against block inclusion using your favorite RPC client.
- Does not implement business logic. Sniping, arbitrage, MEV strategies are out of scope.

This is a utility, not a bot.

## Why leader-aware tip selection

Jito tip accounts are rotated by validators. When you target the tip account that the upcoming leader is most likely to observe, your bundle has a measurably higher landing rate. Random tip selection works as a fallback but leaves performance on the table.

The mapping from leader identity to tip account is deterministic in this package: two callers facing the same leader pick the same tip account. That stability is intentional. It lets validators cache and prioritize bundles efficiently, and it gives you reproducible behavior across processes.

## Install

    go get github.com/romainp-quant/jito-bundle-helper

## Quick start

    package main

    import (
        "context"
        "fmt"
        "log"
        "time"

        jito "github.com/romainp-quant/jito-bundle-helper"
    )

    func main() {
        leader := jito.LeaderInfo{
            Identity: "ValidatorIdentityPublicKey",
            Slot:     250_000_000,
        }

        tipAccount, err := jito.SelectTipAccountForLeader(leader)
        if err != nil {
            log.Fatal(err)
        }

        // Build your transactions here. Each transaction should include a
        // transfer of the tip amount to the selected tip account.
        signedTx := buildAndSignYourTransaction(tipAccount)

        client := jito.NewClient("") // empty string uses the default block engine
        ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
        defer cancel()

        uuid, err := client.SubmitBundle(ctx, []string{signedTx})
        if err != nil {
            log.Fatal(err)
        }
        fmt.Println("Bundle submitted:", uuid)
    }

## Tip selection API

    // Random fallback. Safe default when no leader info is available.
    tip, err := jito.SelectTipAccountRandom()

    // Leader-aware. Deterministic mapping from leader identity to tip account.
    tip, err := jito.SelectTipAccountForLeader(jito.LeaderInfo{
        Identity: "...",
        Slot:     12345,
    })

Get the leader for an upcoming slot from your RPC client (getLeaderSchedule, getSlot) or from a Yellowstone gRPC subscription.

## Block engine endpoints

The client defaults to the mainnet endpoint. For lower latency in production, pick the regional endpoint closest to your workload. See https://docs.jito.wtf for the current list.

    client := jito.NewClient("https://amsterdam.mainnet.block-engine.jito.wtf/api/v1/bundles")

## Tip accounts

The list of tip accounts is hardcoded in tip.go. Verify against https://docs.jito.wtf before relying on it in production. Jito reserves the right to rotate accounts; this list is current as of the package version.

## License

MIT.
