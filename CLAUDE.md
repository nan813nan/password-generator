# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

A password generator and strength checker web app. Two interchangeable backends (Node.js stdlib and Go stdlib) + React/Tailwind frontend (CDN, no build step). All computation in-memory, no database.

## Commands

```bash
# Node.js backend (port 8080)
cd backend-js && node server.js

# Go backend (port 8080)
cd backend && go run main.go

# Build Go backend
cd backend && go build -o password-generator.exe .

# One-click start (auto-detects runtime)
# Windows: start.bat
# Linux/macOS: ./start.sh
```

## Architecture

```
frontend/index.html (React 18 + Tailwind CDN)
  → POST /api/generate       → generator.generate()
  → POST /api/check-strength → strength.analyze()
  → GET  /api/health
```

Both `backend-js/` and `backend/` implement identical APIs and algorithms. The frontend (`localhost:8080`) works with either.

### Node.js backend (`backend-js/`)

- `server.js` — HTTP server, routing, JSON responses, CORS
- `generator.js` — `crypto.randomInt()` based generation, Fisher-Yates shuffle
- `strength.js` — Multi-dimensional scoring

### Go backend (`backend/`)

- `main.go` — HTTP server, CORS/logging middleware
- `handler/handler.go` — Request parsing, validation
- `generator/generator.go` — `crypto/rand` + `math/big` generation
- `strength/strength.go` — Multi-dimensional scoring

## API Contract

| Endpoint | Method | Request Body | Response |
|---|---|---|---|
| `/api/generate` | POST | `{length, includeUpper, includeLower, includeDigits, includeSymbols, excludeAmbiguous}` | `{password, entropy}` |
| `/api/check-strength` | POST | `{password}` | `{score, level, entropy, suggestions}` |
| `/api/health` | GET | — | `{"status":"ok"}` |

## Strength Algorithm

Weighted scoring: **25% length + 30% character diversity + 30% entropy + 15% pattern penalties**.

Pattern detection: repeated chars, sequential runs (abc/123), keyboard patterns (qwerty/asdfgh), common-weak-password blocklist.
