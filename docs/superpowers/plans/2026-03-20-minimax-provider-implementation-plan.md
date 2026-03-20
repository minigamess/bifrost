# MiniMax Provider Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add MiniMax as a new OpenAI-compatible provider with two endpoint variants:
- `minimax-cn-coding-plan` → `https://api.minimaxi.com/v1`
- `minimax-coding-plan` → `https://api.minimaxi.io/v1`

**Architecture:** Category 2 provider (OpenAI-compatible) that delegates to `openai.HandleOpenAI*` functions. Both endpoint variants share the same Go implementation, differentiated by config.json BaseURL.

**Tech Stack:** Go, fasthttp, OpenAI-compatible API

---

## File Structure

### New Files
- `core/providers/minimax/minimax.go` - Provider implementation
- `core/providers/minimax/minimax_test.go` - Provider tests

### Modified Files
- `core/schemas/bifrost.go` - Add ModelProvider constants and StandardProviders entry
- `core/bifrost.go` - Add import and switch cases
- `transports/config.schema.json` - Add provider definitions
- `ui/lib/constants/config.ts` - Add model placeholders
- `ui/lib/constants/icons.tsx` - Add provider icon
- `ui/lib/constants/logs.ts` - Add display name

---

## Task 1: Add ModelProvider Constants

**Files:**
- Modify: `core/schemas/bifrost.go:37-60`
- Modify: `core/schemas/bifrost.go:74-97`

- [ ] **Step 1: Add MinimaxCNCodingPlan and MinimaxCodingPlan constants**

In `core/schemas/bifrost.go`, find the const block starting at line 37. Add:

```go
MinimaxCNCodingPlan ModelProvider = "minimax-cn-coding-plan"
MinimaxCodingPlan   ModelProvider = "minimax-coding-plan"
```

- [ ] **Step 2: Add to StandardProviders list**

Find `StandardProviders` slice at line 74 and add both constants:
```go
var StandardProviders = []ModelProvider{
    // ... existing providers ...
    Nebius,
    XAI,
    Replicate,
    VLLM,
    Runway,
    MinimaxCNCodingPlan,
    MinimaxCodingPlan,
}
```

- [ ] **Step 3: Commit**

```bash
git add core/schemas/bifrost.go
git commit -m "feat(core): add MinimaxCNCodingPlan and MinimaxCodingPlan ModelProvider constants"
```

---

## Task 2: Create Minimax Provider Implementation

**Files:**
- Create: `core/providers/minimax/minimax.go`
- Create: `core/providers/minimax/minimax_test.go`

- [ ] **Step 1: Create minimax.go with basic structure**

```go
// Package minimax implements the Minimax provider and its utility functions.
package minimax

import (
    "strings"
    "time"

    "github.com/maximhq/bifrost/core/providers/openai"
    providerUtils "github.com/maximhq/bifrost/core/providers/utils"
    schemas "github.com/maximhq/bifrost/core/schemas"
    "github.com/valyala/fasthttp"
)

// MinimaxProvider implements the Provider interface for Minimax's API.
type MinimaxProvider struct {
    logger              schemas.Logger
    client              *fasthttp.Client
    networkConfig       schemas.NetworkConfig
    sendBackRawRequest  bool
    sendBackRawResponse bool
}

// NewMinimaxProvider creates a new Minimax provider instance.
func NewMinimaxProvider(config *schemas.ProviderConfig, logger schemas.Logger) (*MinimaxProvider, error) {
    config.CheckAndSetDefaults()

    requestTimeout := time.Second * time.Duration(config.NetworkConfig.DefaultRequestTimeoutInSeconds)
    client := &fasthttp.Client{
        ReadTimeout:         requestTimeout,
        WriteTimeout:        requestTimeout,
        MaxConnsPerHost:     5000,
        MaxIdleConnDuration: 30 * time.Second,
        MaxConnWaitTimeout:  requestTimeout,
        MaxConnDuration:     time.Second * time.Duration(schemas.DefaultMaxConnDurationInSeconds),
        ConnPoolStrategy:    fasthttp.FIFO,
    }

    client = providerUtils.ConfigureProxy(client, config.ProxyConfig, logger)
    client = providerUtils.ConfigureDialer(client)
    client = providerUtils.ConfigureTLS(client, config.NetworkConfig, logger)

    if config.NetworkConfig.BaseURL == "" {
        config.NetworkConfig.BaseURL = "https://api.minimaxi.com/v1"
    }
    config.NetworkConfig.BaseURL = strings.TrimRight(config.NetworkConfig.BaseURL, "/")

    return &MinimaxProvider{
        logger:              logger,
        client:              client,
        networkConfig:       config.NetworkConfig,
        sendBackRawRequest:  config.SendBackRawRequest,
        sendBackRawResponse: config.SendBackRawResponse,
    }, nil
}

// GetProviderKey returns the provider identifier for Minimax.
func (provider *MinimaxProvider) GetProviderKey() schemas.ModelProvider {
    return schemas.MinimaxCNCodingPlan
}
```

- [ ] **Step 2: Implement ListModels, ChatCompletion, ChatCompletionStream**

Add the method implementations following the Groq pattern:

```go
// ListModels performs a list models request to Minimax's API.
func (provider *MinimaxProvider) ListModels(ctx *schemas.BifrostContext, keys []schemas.Key, request *schemas.BifrostListModelsRequest) (*schemas.BifrostListModelsResponse, *schemas.BifrostError) {
    return openai.HandleOpenAIListModelsRequest(
        ctx,
        provider.client,
        request,
        provider.networkConfig.BaseURL+providerUtils.GetPathFromContext(ctx, "/v1/models"),
        keys,
        provider.networkConfig.ExtraHeaders,
        provider.GetProviderKey(),
        providerUtils.ShouldSendBackRawRequest(ctx, provider.sendBackRawRequest),
        providerUtils.ShouldSendBackRawResponse(ctx, provider.sendBackRawResponse),
    )
}

// ChatCompletion performs a chat completion request to the Minimax API.
func (provider *MinimaxProvider) ChatCompletion(ctx *schemas.BifrostContext, key schemas.Key, request *schemas.BifrostChatRequest) (*schemas.BifrostChatResponse, *schemas.BifrostError) {
    return openai.HandleOpenAIChatCompletionRequest(
        ctx,
        provider.client,
        provider.networkConfig.BaseURL+providerUtils.GetPathFromContext(ctx, "/v1/chat/completions"),
        request,
        key,
        provider.networkConfig.ExtraHeaders,
        providerUtils.ShouldSendBackRawRequest(ctx, provider.sendBackRawRequest),
        providerUtils.ShouldSendBackRawResponse(ctx, provider.sendBackRawResponse),
        provider.GetProviderKey(),
        nil,
        nil,
        provider.logger,
    )
}

// ChatCompletionStream performs a streaming chat completion request.
func (provider *MinimaxProvider) ChatCompletionStream(ctx *schemas.BifrostContext, postHookRunner schemas.PostHookRunner, key schemas.Key, request *schemas.BifrostChatRequest) (chan *schemas.BifrostStreamChunk, *schemas.BifrostError) {
    var authHeader map[string]string
    if v := key.Value.GetValue(); v != "" {
        authHeader = map[string]string{"Authorization": "Bearer " + v}
    }
    return openai.HandleOpenAIChatCompletionStreaming(
        ctx,
        provider.client,
        provider.networkConfig.BaseURL+"/v1/chat/completions",
        request,
        authHeader,
        provider.networkConfig.ExtraHeaders,
        providerUtils.ShouldSendBackRawRequest(ctx, provider.sendBackRawRequest),
        providerUtils.ShouldSendBackRawResponse(ctx, provider.sendBackRawResponse),
        provider.GetProviderKey(),
        postHookRunner,
        nil,
        nil,
        nil,
        nil,
        nil,
        provider.logger,
    )
}
```

- [ ] **Step 3: Implement Responses and ResponsesStream**

```go
// Responses performs a responses request to the Minimax API.
func (provider *MinimaxProvider) Responses(ctx *schemas.BifrostContext, key schemas.Key, request *schemas.BifrostResponsesRequest) (*schemas.BifrostResponsesResponse, *schemas.BifrostError) {
    chatResponse, err := provider.ChatCompletion(ctx, key, request.ToChatRequest())
    if err != nil {
        return nil, err
    }
    response := chatResponse.ToBifrostResponsesResponse()
    response.ExtraFields.RequestType = schemas.ResponsesRequest
    response.ExtraFields.Provider = provider.GetProviderKey()
    response.ExtraFields.ModelRequested = request.Model
    return response, nil
}

// ResponsesStream performs a streaming responses request.
func (provider *MinimaxProvider) ResponsesStream(ctx *schemas.BifrostContext, postHookRunner schemas.PostHookRunner, key schemas.Key, request *schemas.BifrostResponsesRequest) (chan *schemas.BifrostStreamChunk, *schemas.BifrostError) {
    ctx.SetValue(schemas.BifrostContextKeyIsResponsesToChatCompletionFallback, true)
    return provider.ChatCompletionStream(ctx, postHookRunner, key, request.ToChatRequest())
}
```

- [ ] **Step 4: Implement all unsupported operation methods**

Add stub methods returning `UnsupportedOperationError` for:
- TextCompletion
- TextCompletionStream
- Embedding
- Speech
- SpeechStream
- Transcription
- TranscriptionStream
- ImageGeneration
- ImageGenerationStream
- ImageEdit
- ImageEditStream
- ImageVariation
- Rerank
- VideoGeneration
- VideoRetrieve
- VideoDownload
- VideoDelete
- VideoList
- VideoRemix
- BatchCreate, BatchList, BatchRetrieve, BatchCancel, BatchDelete, BatchResults
- FileUpload, FileList, FileRetrieve, FileDelete, FileContent
- CountTokens
- ContainerCreate, ContainerList, ContainerRetrieve, ContainerDelete
- ContainerFileCreate, ContainerFileList, ContainerFileRetrieve, ContainerFileContent, ContainerFileDelete
- Passthrough
- PassthroughStream

- [ ] **Step 5: Create minimax_test.go with basic tests**

```go
package minimax

import (
    "testing"
    "github.com/maximhq/bifrost/core/providers/openai"
    providerUtils "github.com/maximhq/bifrost/core/providers/utils"
    schemas "github.com/maximhq/bifrost/core/schemas"
)

func TestNewMinimaxProvider(t *testing.T) {
    config := &schemas.ProviderConfig{
        NetworkConfig: schemas.NetworkConfig{
            DefaultRequestTimeoutInSeconds: 30,
        },
    }
    logger := schemas.NewDefaultLogger(schemas.LogLevelInfo)
    
    provider, err := NewMinimaxProvider(config, logger)
    if err != nil {
        t.Fatalf("NewMinimaxProvider failed: %v", err)
    }
    
    if provider == nil {
        t.Fatal("Provider should not be nil")
    }
    
    if provider.GetProviderKey() != schemas.MinimaxCNCodingPlan {
        t.Errorf("Expected provider key %s, got %s", schemas.MinimaxCNCodingPlan, provider.GetProviderKey())
    }
}
```

- [ ] **Step 6: Run tests to verify they pass**

```bash
cd core/providers/minimax && go test -v ./...
```

- [ ] **Step 7: Commit**

```bash
git add core/providers/minimax/
git commit -m "feat(core): add Minimax provider implementation"
```

---

## Task 3: Register Provider in Bifrost Core

**Files:**
- Modify: `core/bifrost.go:6-47`
- Modify: `core/bifrost.go:3572-3619`

- [ ] **Step 1: Add import**

In `core/bifrost.go`, add import for minimax package (alphabetically ordered):

```go
import (
    // ... existing imports ...
    "github.com/maximhq/bifrost/core/providers/mistral"
    "github.com/maximhq/bifrost/core/providers/minimax"
    "github.com/maximhq/bifrost/core/providers/nebius"
    // ... rest ...
)
```

- [ ] **Step 2: Add switch cases with provider-specific default baseURL**

Find the switch statement around line 3572 and add:

```go
case schemas.MinimaxCNCodingPlan:
    if config.NetworkConfig.BaseURL == "" {
        config.NetworkConfig.BaseURL = "https://api.minimaxi.com/v1"
    }
    return minimax.NewMinimaxProvider(config, bifrost.logger)
case schemas.MinimaxCodingPlan:
    if config.NetworkConfig.BaseURL == "" {
        config.NetworkConfig.BaseURL = "https://api.minimaxi.io/v1"
    }
    return minimax.NewMinimaxProvider(config, bifrost.logger)
```

Add them before the `default` case. Note: defaults are set in the switch to allow different default URLs for each variant.

- [ ] **Step 3: Build to verify no errors**

```bash
cd core && go build ./...
```

- [ ] **Step 4: Commit**

```bash
git add core/bifrost.go
git commit -m "feat(core): register Minimax provider in Bifrost"
```

---

## Task 4: Add UI and Config Schema Integration

**Files:**
- Modify: `transports/config.schema.json`
- Modify: `ui/lib/constants/config.ts`
- Modify: `ui/lib/constants/icons.tsx`
- Modify: `ui/lib/constants/logs.ts`

- [ ] **Step 1: Add to config.schema.json**

Find the provider definitions section in `transports/config.schema.json` and add:

```json
"minimax-cn-coding-plan": {
    "type": "object",
    "description": "Minimax China Coding Plan - OpenAI-compatible API"
},
"minimax-coding-plan": {
    "type": "object", 
    "description": "Minimax Coding Plan - OpenAI-compatible API"
}
```

- [ ] **Step 2: Add to config.ts**

Add model placeholder and key requirement for each provider variant.

- [ ] **Step 3: Add to icons.tsx**

Add a Minimax icon (can use a generic placeholder or derive from existing patterns).

- [ ] **Step 4: Add to logs.ts**

Add display name entries for both provider variants.

- [ ] **Step 5: Commit**

```bash
git add transports/config.schema.json ui/lib/constants/config.ts ui/lib/constants/icons.tsx ui/lib/constants/logs.ts
git commit -m "feat(ui): add Minimax provider UI integration"
```

---

## Task 5: Final Verification

- [ ] **Step 1: Run full build**

```bash
cd core && go build ./... && cd ../transports && go build ./...
```

- [ ] **Step 2: Run lint if available**

```bash
make lint
```

- [ ] **Step 3: Verify provider loads correctly**

Create a minimal config.json with minimax-cn-coding-plan and verify startup.
