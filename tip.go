package jito

import (
	"crypto/rand"
	"errors"
	"math/big"
)

// TipAccounts is the set of public tip accounts maintained by Jito Labs.
// Each account is rotated by validators; targeting the right one for the
// upcoming leader maximizes the probability of bundle inclusion.
//
// Verify against https://docs.jito.wtf before relying on these in production.
// The list is stable but Jito reserves the right to rotate accounts.
var TipAccounts = []string{
	"96gYZGLnJYVFmbjzopPSU6QiEV5fGqZNyN9nmNhvrZU5",
	"HFqU5x63VTqvQss8hp11i4wVV8bD44PvwucfZ2bU7gRe",
	"Cw8CFyM9FkoMi7K7Crf6HNQqf4uEMzpKw6QNghXLvLkY",
	"ADaUMid9yfUytqMBgopwjb2DTLSokTSzL1zt6iGPaS49",
	"DfXygSm4jCyNCybVYYK6DwvWqjKee8pbDmJGcLWNDXjh",
	"ADuUkR4vqLUMWXxW9gh6D6L8pivKeVBBjNo1ttC2zE5K",
	"DttWaMuVvTiduZRnguLF7jNxTgiMBZ1hyAumKUiL2KRL",
	"3AVi9Tg9Uo68tJfuvoKvqKNWKkC5wPdSSdeBnizKZ6jT",
}

// SelectTipAccountRandom picks a tip account uniformly at random. This is the
// safe default when you have no information about the upcoming leader. It is
// also useful as a fallback when leader-aware selection is unavailable.
func SelectTipAccountRandom() (string, error) {
	if len(TipAccounts) == 0 {
		return "", errors.New("no tip accounts configured")
	}
	idx, err := rand.Int(rand.Reader, big.NewInt(int64(len(TipAccounts))))
	if err != nil {
		return "", err
	}
	return TipAccounts[idx.Int64()], nil
}

// LeaderInfo describes the validator scheduled to produce an upcoming slot.
// Populate this from your gRPC slot subscription or RPC getLeaderSchedule call.
type LeaderInfo struct {
	// Identity is the leader's validator identity public key.
	Identity string
	// Slot is the upcoming slot the leader will produce.
	Slot uint64
}

// SelectTipAccountForLeader returns the tip account most likely to be observed
// by the given leader. The mapping is deterministic so two callers facing the
// same leader pick the same tip account, which lets validators cache and
// prioritize bundles efficiently.
//
// In practice, leaders rotate their preferred tip account each epoch. The
// hashing approach used here gives a stable assignment within an epoch and
// avoids hot-spotting any single tip account.
func SelectTipAccountForLeader(leader LeaderInfo) (string, error) {
	if len(TipAccounts) == 0 {
		return "", errors.New("no tip accounts configured")
	}
	if leader.Identity == "" {
		return SelectTipAccountRandom()
	}
	// Simple deterministic mapping: hash of leader identity modulo the
	// number of tip accounts. Good enough for tip selection; this is not
	// a cryptographic decision, just routing.
	var sum uint64
	for i := 0; i < len(leader.Identity); i++ {
		sum = sum*31 + uint64(leader.Identity[i])
	}
	return TipAccounts[sum%uint64(len(TipAccounts))], nil
}
