# DZ SaaS Chatbot

A fast and interactive AI customer service chatbot for an Algerian online store. It answers in Algerian Darja using the Groq API.

This is a fun rewrite of the original project into a small and clean application. It is not a production system.

## Features

- Fast replies from Groq models.
- Grounded answers: the bot answers only from the store data in `config/config.yaml`.
- A polite fallback when the answer is not in the guide.
- A simple web chat interface in plain HTML, CSS and JavaScript.
- A small Go backend, with the chat logic kept in a separate Python module.

## Tech stack

- Backend: Go
- Chat logic: Python with the Groq SDK
- Frontend: vanilla HTML, CSS and JavaScript
- Data: YAML

## Project structure

```text
cmd/server/main.go    starts the HTTP server
internal/             Go handler, Python client and config
web/                  index.html, styles.css and app.js
src/                  chat.py, llm.py and knowledge.py
config/config.yaml    products, prices and policies
```

## Setup

1. Clone your fork:

   ```bash
   git clone https://github.com/BayanDrp/dz-saas-chatbot.git
   cd dz-saas-chatbot
   ```

2. Install the Python dependencies:

   ```bash
   pip install -r requirements.txt
   ```

3. Copy the environment template and set your Groq API key:

   ```bash
   cp .env.example .env
   ```

   ```text
   GROQ_API_KEY=your_key_here
   ```

4. Start the server:

   ```bash
   go run ./cmd/server
   ```

5. Open `http://localhost:8080` in your browser.

## Configuration

Products, prices, sizes, delivery and return policies live in `config/config.yaml`. The API key is read from the environment. It is never stored in YAML or committed to git.

## How it works

The browser sends a message to the Go server. The server starts `python3 src/chat.py`, passes the message and the conversation history as JSON on stdin, and reads the reply as JSON on stdout. `chat.py` uses `knowledge.py` to select relevant store data and `llm.py` to call Groq. Answers stay in Darja and follow the strict rule of answering only from the store guide.

## Status

The files are currently a scaffold. The implementation is in progress.

## Credit

Based on the original DZ SaaS Chatbot by aichourabdou.
