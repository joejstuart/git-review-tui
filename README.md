# git-review-tui

A terminal UI for reviewing branch commits with an integrated LLM chat. Walk through each commit's diff with syntax highlighting, select code, and ask questions about the changes using a local Ollama model.

## Features

- **Commit navigation** -- step through each commit on a branch with left/right arrows
- **Syntax-highlighted diffs** -- additions, deletions, hunks, and file headers are color-coded
- **LLM chat panel** -- ask questions about the current commit via Ollama; the full diff and commit metadata are provided as context
- **Code selection** -- select lines in the diff and ask targeted questions about the selected code
- **Commit search** -- fuzzy search across commit subjects and hashes
- **Per-commit chat history** -- conversations are preserved when navigating between commits
- **Streaming responses** -- LLM tokens stream in real-time

## Install

```bash
go install github.com/jstuart/git-review-tui@latest
```

Or build from source:

```bash
git clone https://github.com/jstuart/git-review-tui.git
cd git-review-tui
make build
```

Requires [Ollama](https://ollama.ai) running locally for the chat feature. The diff viewer works without it.

## Usage

```bash
cd /path/to/your/repo
git-review-tui
```

### Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--repo` | `.` | Path to git repository |
| `--base` | `main` | Base branch to compare against |
| `--model` | `gemma4:latest` | Ollama model name |
| `--ollama-url` | `http://localhost:11434` | Ollama API base URL |

### Key Bindings

#### Diff Navigation
| Key | Action |
|-----|--------|
| `left` / `h` | Previous commit |
| `right` / `l` | Next commit |
| `up` / `down` | Scroll diff |
| `?` | Search commits |

#### Code Selection
| Key | Action |
|-----|--------|
| `v` | Start/finish selection |
| `up` / `down` | Extend selection |
| `esc` | Cancel selection |
| `/` | Ask about selected code |

#### Chat
| Key | Action |
|-----|--------|
| `/` | Focus chat input |
| `enter` | Send message |
| `up` / `down` | Scroll chat history |
| `esc` | Return to diff |
| `tab` | Toggle chat panel |

#### General
| Key | Action |
|-----|--------|
| `q` | Quit |

## Layout

```
+--[ Commit 3/8: feat: add OPA evaluator ]--------+--[ Chat ]--------+
|                                                   |                  |
|  diff --git a/internal/evaluator/opa.go ...      | You: What does   |
|  +++ b/internal/evaluator/opa.go                 | this change?     |
|  @@ -0,0 +1,234 @@                              |                  |
|  +package evaluator                              | AI: This commit  |
|  +                                               | adds a direct    |
|  +type opaEvaluator struct {                     | OPA evaluator... |
|  ...                                             |                  |
|                                                   |                  |
+---------------------------------------------------+------------------+
| ←/→ navigate  ↑/↓ scroll  v select  ? search  / chat  q quit        |
+----------------------------------------------------------------------+
```

## Dependencies

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) -- TUI framework
- [Bubbles](https://github.com/charmbracelet/bubbles) -- TUI components (viewport, textarea)
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) -- Styling
- [Ollama](https://ollama.ai) -- Local LLM inference (optional, for chat)

## License

MIT
