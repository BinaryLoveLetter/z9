# Vision Capability Plan

Date: 2026-05-22

## Goal

Give Alaric a Codex-like visual understanding loop:

```text
screenshot / uploaded image / DOM / logs / source
  -> visual observation
  -> main agent reasoning
  -> action
  -> re-capture and verify
```

The important point is that the main coding model does not always need to be multimodal. If the selected model can see images, Alaric should send images directly. If it cannot, Alaric should call a dedicated vision adapter and feed the returned observation back to the main agent as text.

## Current State

- `browser.screenshot` exists and returns a `data:image/png;base64,...` PNG string from `chromedp.CaptureScreenshot`.
- `types.ImageURLContent` exists, but provider conversion does not currently send it as image input.
- OpenAI, Anthropic, and Gemini providers currently convert mainly text/tool parts.
- MiniMax M2.7 is currently treated as a text provider in this project. Public MiniMax product pages classify M2.7 as a text model, so image input support must be verified against official API docs before direct vision routing.

## Target Architecture

```text
BrowserTool / Upload
  -> ImageArtifact
     - id
     - mime_type
     - data_url or file_path
     - width / height
     - source
     - created_at
  -> VisionService.Analyze(ctx, image, prompt, options)
     -> VisionObservation
        - summary
        - text_seen
        - ui_elements
        - layout_issues
        - risk_flags
        - suggested_actions
        - confidence
  -> Harness appends:
     - raw image part when active model supports vision
     - text observation when active model is text-only
```

## Capability Modes

### Mode A: Native Vision

Use when the active model/provider supports image input.

- OpenAI: send `input_image` / image URL or base64 data URL through the Responses API.
- Anthropic: send an `image` content block with base64 or URL source through Messages API.
- Gemini: send image parts using inline data or File API.

Expected result: closest to Codex-style understanding.

### Mode B: Vision Adapter

Use when the active model is text-only.

- Main model remains MiniMax/OpenAI-compatible/text model.
- A separate vision provider analyzes screenshots.
- The main agent receives structured text observations.

Expected result: strong practical behavior even with a text-only main model.

### Mode C: Local Fallback

Use when no paid vision provider is configured.

- DOM/accessibility tree summary.
- OCR for screenshot text.
- Pixel/layout checks for blank page, clipping, overlap, contrast, viewport fit.
- Screenshot diffing for before/after verification.

Expected result: not equivalent to real vision, but useful for UI smoke, regression checks, and simple page understanding.

## Implementation Phases

### Phase 1: Image Artifact Foundation

Files likely touched:

- `internal/types/types.go`
- `internal/tools/browser.go`
- `internal/executor`
- `internal/harness`
- `internal/db`

Tasks:

1. Add an image-capable tool result shape.
2. Keep base64 PNG out of ordinary chat text.
3. Store image metadata separately from conversation text.
4. Add size guards and redaction rules.
5. Add tests for screenshot result shape and persistence.

Acceptance:

- Screenshot still works.
- Tool result contains image metadata.
- Chat history is not polluted by huge base64 strings.

### Phase 2: Vision Service Interface

Add:

```go
type VisionService interface {
    Analyze(ctx context.Context, image ImageArtifact, prompt string, opts VisionOptions) (VisionObservation, error)
    Capabilities() VisionCapabilities
}
```

Tasks:

1. Add `VisionObservation` with structured fields.
2. Add `VisionCapabilities` to model/provider metadata.
3. Add config keys:
   - `vision.enabled`
   - `vision.provider`
   - `vision.model`
   - `vision.max_image_bytes`
   - `vision.detail`
   - `vision.fallback_mode`
4. Surface status in `/api/status`.

Acceptance:

- System can report whether native vision, adapter vision, or fallback is active.
- No API keys are stored in repo files.

### Phase 3: Provider Vision Adapters

Priority:

1. OpenAI vision adapter.
2. Gemini vision adapter.
3. Anthropic vision adapter.
4. MiniMax only after official image-input support is confirmed.

Tasks:

1. Convert `ImageURLContent` to each provider's image format.
2. Add adapter-only calls that return `VisionObservation`.
3. Add model capability checks so text-only models do not silently receive image content.
4. Add provider tests using mocked HTTP servers.

Acceptance:

- Native vision model receives image parts.
- Text-only model produces a clear error or uses adapter fallback.
- Mock tests verify exact outgoing JSON shape.

### Phase 4: Browser Screenshot Analyze Tool

Add a new high-level action:

```json
{
  "action": "screenshot_analyze",
  "prompt": "检查当前页面是否有布局错位、遮挡、文字溢出或白屏",
  "detail": "high"
}
```

Behavior:

1. Capture screenshot.
2. Collect DOM/accessibility summary.
3. Call `VisionService.Analyze`.
4. Return structured observation to the agent.

Acceptance:

- The agent can ask what is wrong with the current UI and receive a useful visual report.
- The report includes enough detail to guide code changes.

### Phase 5: Agent Visual Verification Loop

Tasks:

1. Add a UI verification recipe:
   - open page
   - capture screenshot
   - analyze visual issues
   - change code
   - rebuild/reload
   - capture again
   - compare observations
2. Add release checklist items for visual smoke:
   - blank page detection
   - text overflow
   - modal overlap
   - mobile viewport
   - desktop viewport
3. Add session events for visual observations.

Acceptance:

- A frontend task can end with visual before/after evidence.
- Release checklist can fail on serious visible UI defects.

## Product UX

Add visible controls:

- `Analyze screenshot` button in Web UI.
- `Attach image` in composer.
- `Vision status` in Health/Vault panel.
- Clear message when current model cannot see images and adapter/fallback is used.

Suggested slash commands:

- `/vision status`
- `/vision analyze current screen`
- `/vision compare before after`
- `/vision model <provider>/<model>`

## Safety and Cost Controls

- Never commit image data or API keys.
- Do not persist screenshots by default unless user opts in.
- Redact screenshots in logs.
- Cap image dimensions and bytes before sending to providers.
- Prefer `detail=low` for smoke checks and `detail=high` only for UI debugging.
- Add per-run vision budget limits.
- Block or warn on CAPTCHA and sensitive screens.

## Testing Strategy

Unit tests:

- Image artifact creation.
- Provider JSON conversion.
- Capability routing.
- Fallback selection.

Integration tests:

- Browser screenshot produces image artifact.
- `screenshot_analyze` returns mocked observation.
- Text-only model uses adapter result.
- Native vision model receives image part.

E2E tests:

- Local test page with deliberate UI defects.
- Mobile and desktop screenshot analysis.
- Before/after visual verification flow.

## Rollout Plan

1. Phase 1 and 2 first: foundation without changing model behavior.
2. Add OpenAI or Gemini adapter behind config flag.
3. Add `browser.screenshot_analyze`.
4. Add UI button and slash command.
5. Add release visual smoke checks.
6. Only then expand to more providers.

## Recommended First Slice

Implement:

- `ImageArtifact`
- `VisionService` interface
- mock vision service
- `browser.screenshot_analyze` using mock/disabled service
- `/api/status` vision section
- focused tests

This creates the product and engineering seam without requiring a real paid vision key on day one.

## References

- OpenAI Responses API supports text and image inputs, including `input_image` with `image_url` or base64 data URLs: https://platform.openai.com/docs/api-reference/responses/compact?api-mode=responses
- OpenAI image/vision guide describes image URLs, base64 data URLs, files, and image token costs: https://platform.openai.com/docs/guides/images-vision
- Anthropic vision docs describe Claude image input, base64/URL/file image sources, limits, and costs: https://docs.anthropic.com/en/docs/build-with-claude/vision
- Anthropic model overview lists Claude 4/3 model families with text and image input: https://docs.anthropic.com/en/docs/about-claude/models/overview
- Gemini image understanding docs describe multimodal image input through Gemini API: https://ai.google.dev/gemini-api/docs/vision
- MiniMax public product page currently labels M2.7 as a text model; direct image input support should be verified in official platform docs before implementation: https://www.minimaxi.com/
