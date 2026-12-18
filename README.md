# DZ SaaS Chatbot

A small and friendly AI chatbot written for fun. It replies in Algerian Darja using the Groq API, keeps the conversation history, and lets you pick a model from a dropdown.

This is a lightweight rewrite of the original project. It is not a production system.

## Features

- Multi-turn chat: the browser sends the conversation history with every message.
- Model dropdown populated from `config/config.yaml`, with the default model preselected.
- Dark ChatGPT-style interface, in Arabic with RTL layout.
- Small Go backend that runs the Python brain as a child process using JSON over stdin and stdout.
- The API key is read from the environment, never from code or YAML.

## Requirements

- Go 1.22 or newer. The backend uses only the Go standard library, so there are no Go modules to install.
- Python 3.11 or newer.
- Python libraries, listed in `requirements.txt`:
  - `groq` for the Groq API client.
  - `pyyaml` for reading `config/config.yaml`.

## Setup

1. Clone your fork:

   ```bash
   git clone https://github.com/BayanDrp/dz-saas-chatbot.git
   cd dz-saas-chatbot
   ```

2. Install the Python dependencies:

   ```bash
   make deps
   ```

3. Create your environment file and add your Groq key:

   ```bash
   cp .env.example .env
   ```

   Then set the real key in `.env`:

   ```text
   GROQ_API_KEY=your_key_here
   ```

   The `.env` file is ignored by git.

4. Start the server:

   ```bash
   make run
   ```

5. Open `http://localhost:8080` in your browser.

## Makefile

The Makefile keeps the common commands short:

| Command | What it does |
| --- | --- |
| `make deps` | Installs the Python libraries from `requirements.txt`. |
| `make run` | Starts the Go server with `go run ./cmd/server`. |
| `make build` | Builds the server into `bin/server`. |
| `make fmt` | Formats the Go files with `gofmt`. |
| `make vet` | Runs `go vet ./...`. |
| `make clean` | Removes the `bin/` directory. |

## Project structure

```text
cmd/server/main.go    starts the HTTP server
internal/             Go handler, Python client and config reader
web/                  index.html, about.html, styles.css and app.js
src/                  chat.py, llm.py and knowledge.py
config/config.yaml    model settings and store data
Makefile              common commands
```

## How it works

The browser sends a POST request with the message, the conversation history and the chosen model. `internal/chat.go` passes these to `internal/client.go`, which runs `python3 src/chat.py` and sends the data as JSON on stdin. `src/chat.py` builds a Darja system prompt, calls `src/llm.py`, and writes `{"reply": "..."}` to stdout. `app.js` adds the user and assistant bubbles to the page.

The Go server also serves the static files in `web/`, and renders the model dropdown from `config/config.yaml` on page load.

## Configuration

`config/config.yaml` holds `default_model` and `available_models`. It also still contains the original store products and policies. The store guide is currently unused because the app is a normal chatbot for now. `src/knowledge.py` can read it when we want to bring that feature back.

## Credit

Created by Abdelbari and Drpisto 2, based on the original DZ SaaS Chatbot by aichourabdou.
