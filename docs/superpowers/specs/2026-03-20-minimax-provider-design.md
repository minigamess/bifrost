# MiniMax Provider Implementation

## Context

Add MiniMax as a new OpenAI-compatible provider in Bifrost. Two endpoint variants are planned:
- `minimax-cn-coding-plan` → Base URL: `https://api.minimaxi.com/v1`
- `minimax-coding-plan` → User-configured endpoint

Both share the same Go implementation, differentiated by `config.json` settings.

## Design

### Provider Type

Category 2 (OpenAI-compatible): delegates to `openai.HandleOpenAI*` functions.

### Files to Create

```
core/providers/minimax/
├── minimax.go          # Provider implementation (~150 lines)
└── minimax_test.go    # Tests
```

### Files to Modify

| File | Changes |
|------|---------|
| `core/schemas/bifrost.go` | Add `MinimaxCNCodingPlan` and `MinimaxCodingPlan` constants; add to `StandardProviders` |
| `core/bifrost.go` | Add import + two switch cases |
| `transports/config.schema.json` | Add provider definitions |
| `ui/lib/constants/config.ts` | Add model placeholders |
| `ui/lib/constants/icons.tsx` | Add icon |
| `ui/lib/constants/logs.ts` | Add display name |

### Endpoint Configuration

| Provider Name | Base URL |
|---------------|----------|
| `minimax-cn-coding-plan` | `https://api.minimaxi.com/v1` |
| `minimax-coding-plan` | `https://api.minimaxi.io/v1` |

### Supported Operations

- `ChatCompletion` - via `openai.HandleOpenAIChatCompletionRequest`
- `ChatCompletionStream` - via `openai.HandleOpenAIChatCompletionStreaming`
- `ListModels` - via `openai.HandleOpenAIListModelsRequest`
- `Responses` - via `openai.HandleOpenAIResponsesRequest`
- `ResponsesStream` - via `openai.HandleOpenAIResponsesStreaming`

### Unsupported Operations

All others return `UnsupportedOperationError`:
- TextCompletion, Embedding, Speech, Transcription, ImageGeneration, etc.

### Special Handling

- `reasoning_split` via `extra_body`: MiniMax's thinking content separated into `reasoning_details` field
- `temperature` range (0.0, 1.0] - enforced by MiniMax API

## Implementation Notes

1. Constructor pattern matches Groq (strings.TrimRight, configurable BaseURL)
2. Both provider names use `minimax.NewMinimaxProvider` constructor
3. Default baseURLs are set in `bifrost.go` switch cases (not in constructor) to allow different defaults per variant
4. `GetProviderKey()` returns the actual provider name from config
