package domain

import "strings"

func IdempotencyScope(householdID, actorID, operation, key string) string {
	parts := []string{householdID, actorID, operation, key}
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return strings.Join(parts, ":")
}
