package clients

import (
	"testing"
	"time"
)

func TestServiceConfigFromEnvUsesExplicitBudgets(t *testing.T) {
	t.Setenv("IDENTITY_GRPC_ADDR", "identity:7001")
	t.Setenv("SERVICE_CALL_TIMEOUT", "750ms")
	t.Setenv("SERVICE_RETRY_BUDGET", "3")

	config := ServiceConfigFromEnv()
	if config.IdentityAddress != "identity:7001" {
		t.Fatalf("identity address = %q", config.IdentityAddress)
	}
	if config.CallTimeout != 750*time.Millisecond || config.RetryBudget != 3 {
		t.Fatalf("config = %+v", config)
	}
}

func TestServiceConfigFromEnvRejectsInvalidValues(t *testing.T) {
	t.Setenv("SERVICE_CALL_TIMEOUT", "not-a-duration")
	t.Setenv("SERVICE_RETRY_BUDGET", "-1")

	config := ServiceConfigFromEnv()
	if config.CallTimeout != 2*time.Second || config.RetryBudget != 1 {
		t.Fatalf("invalid values were not replaced: %+v", config)
	}
}
