# Alaric for VS Code

AI-powered coding agent directly in VS Code. Chat, fix, explain, and review code with Alaric.

## Features

- **Chat Panel** — Side panel chat with Alaric, powered by your configured LLM provider
- **Fix Code** — Select code with errors, press `Ctrl+Shift+F` to get fixes
- **Explain Code** — Select any code, right-click → "Explain Selected Code"
- **Inline Completions** — AI-powered code suggestions as you type
- **Diff Review** — Accept or reject suggested changes with `Ctrl+Shift+Y` / `Ctrl+Shift+N`

## Requirements

- Alaric backend running locally (`alaric --web` on `http://127.0.0.1:9876`)
- At least one LLM provider configured via environment variable

## Getting Started

1. Start the Alaric backend:
   ```bash
   alaric --web
   ```

2. Install this extension from the `.vsix` file or VS Code marketplace.

3. The status bar shows connection status:
   - `$(hubot) Alaric` — Connected
   - `$(circle-slash) Alaric` — Not connected (run `alaric --web`)

4. Open the chat panel: `Ctrl+Shift+L`

## Commands

| Command | Shortcut | Description |
|---------|----------|-------------|
| Alaric: Open Chat | `Ctrl+Shift+L` | Open the chat side panel |
| Alaric: Fix Selected Code | `Ctrl+Shift+F` | Fix code issues in selection |
| Alaric: Explain Selected Code | — | Explain the selected code |
| Alaric: Accept Suggested Changes | `Ctrl+Shift+Y` | Accept diff suggestions |
| Alaric: Reject Suggested Changes | `Ctrl+Shift+N` | Reject diff suggestions |

## Configuration

| Setting | Default | Description |
|---------|---------|-------------|
| `alaric.apiUrl` | `http://127.0.0.1:9876` | Alaric backend URL |

## License

MIT
