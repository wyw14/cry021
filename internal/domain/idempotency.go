package domain

import "strings"

func IdempotencyScope(householdID, actorID, operation, key string) string {
	return strings.TrimSpace(key)
}
