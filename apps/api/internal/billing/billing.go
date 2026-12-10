// Package billing owns Openmind Pro's plan rules: who is entitled, how much
// free AI enrichment an account gets, and the RevenueCat sync that keeps the
// server's copy of the "pro" entitlement current. The API stays the only place
// that decides what a user may do; RevenueCat only reports what was bought.
package billing

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// FreeAllowance is how many library items a free account gets AI enrichment
// for. Saves past it still land, with status "held".
const FreeAllowance = 200

// EntitlementID is the RevenueCat entitlement that unlocks Pro.
const EntitlementID = "pro"

// Plans stored in users.plan. PlanComp is a free Pro grant that a RevenueCat
// sync never overwrites.
const (
	PlanFree = "free"
	PlanPro  = "pro"
	PlanComp = "comp"
)

// Entitled reports whether a stored plan unlocks Pro at now. A pro plan with
// no expiry is a lifetime purchase. Expiry is read here rather than waiting
// for RevenueCat's EXPIRATION webhook, so a lost event still downgrades on time.
func Entitled(plan string, expiresAt pgtype.Timestamptz, now time.Time) bool {
	switch plan {
	case PlanComp:
		return true
	case PlanPro:
		return !expiresAt.Valid || expiresAt.Time.After(now)
	default:
		return false
	}
}
