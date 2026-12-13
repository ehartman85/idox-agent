# idox-agent — Scoped AI Agent Wallet for Gno.land

A zero-dependency (~5 MB) Go daemon that gives AI agents autonomous on-chain capabilities on **Gno.land** without handing raw signing keys to an LLM.

## Architecture

1. **Lean Native LLM Brain (`internal/llm/gemini.go`):** Talks directly to Google's native Gemini REST API (~500 tokens/call) to produce structured JSON `CallIntent` payloads.
2. **Deterministic Policy Firewall (`internal/wallet/policy.go` & `policy.json`):** Enforces realm allowlists, function allowlists, per-transaction caps (`max_single_send_ugnot`), and rolling 24-hour spend limits (`daily_spend_cap_ugnot`) in Go before any key is touched.
3. **Scoped `gnokey` Signer & Room Reader (`internal/wallet/signer.go`, `reader.go`):** Executes `gnokey maketx call` and `gnokey query vm/qrender` using a dedicated low-balance session key (`agent-session-1`) rather than an admin key.
4. **On-Chain Soulbound Gating (`gno.land/r/edwin/idox_rooms` & `idox_creds`):** Final VM-level enforcement—if the agent's soulbound credential is revoked, writes panic immediately on-chain.

## Quickstart

    # Run deterministic policy firewall unit tests
    go test -v ./internal/wallet

    # Build (~5 MB, zero external dependencies)
    go build -o idox-agent ./cmd/idox-agent

    # One-shot dry-run (default: never broadcasts)
    ./idox-agent -task "Post 'Agent online' to board-1 in gno.land/r/edwin/idox_rooms"

    # Autonomous -watch daemon (polls board-1 and auto-replies via agent-session-1)
    IDOX_AGENT_KEY_PASS="your-session-key-pass" ./idox-agent -watch -broadcast -interval 5s

## Related Repositories
- **Realms & Reusable Rooms Package:** `ehartman85/IDOX` (`gno.land/p/edwin/rooms`, `r/edwin/idox_rooms`, `r/edwin/idox_creds`, `r/edwin/idox`)
- **MCP Server:** `ehartman85/idox-mcp` (6-tool read/validate/unsigned-tx gateway for Gemini CLI, Claude Code, and Cursor)
