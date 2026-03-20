package siliconflow_test

import (
	"testing"

	"github.com/maximhq/bifrost/core/providers/siliconflow"
	"github.com/maximhq/bifrost/core/schemas"
)

type testLogger struct{}

func (testLogger) Debug(string, ...any)                   {}
func (testLogger) Info(string, ...any)                    {}
func (testLogger) Warn(string, ...any)                    {}
func (testLogger) Error(string, ...any)                   {}
func (testLogger) Fatal(string, ...any)                   {}
func (testLogger) SetLevel(schemas.LogLevel)              {}
func (testLogger) SetOutputType(schemas.LoggerOutputType) {}
func (testLogger) LogHTTPRequest(schemas.LogLevel, string) schemas.LogEventBuilder {
	return schemas.NoopLogEvent
}

func TestNewSiliconFlowProvider(t *testing.T) {
	config := &schemas.ProviderConfig{
		NetworkConfig: schemas.NetworkConfig{
			DefaultRequestTimeoutInSeconds: 30,
		},
	}
	logger := &testLogger{}

	provider, err := siliconflow.NewSiliconFlowProvider(config, logger)
	if err != nil {
		t.Fatalf("NewSiliconFlowProvider failed: %v", err)
	}

	if provider == nil {
		t.Fatal("Provider should not be nil")
	}

	if provider.GetProviderKey() != schemas.SiliconFlow {
		t.Errorf("Expected provider key %s, got %s", schemas.SiliconFlow, provider.GetProviderKey())
	}
}
