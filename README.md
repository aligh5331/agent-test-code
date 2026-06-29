# Agent Test Code — Calculator Package

A minimal Go calculator package (`internal/calculator`) built using the **5-agentic coding pipeline** from the [agent-config](https://github.com/aligh5331/agent-config) stack.

## How it was built

| Stage | Agent | Output |
|-------|-------|--------|
| **Architect** | DeepSeek V4 Flash | Package boundaries, interface contract, ADR-001 with 4 alternatives |
| **Librarian** | DeepSeek V4 Flash | Spec validation, feature file |
| **Builder** | Qwen3.6-28B (local) | Calc struct, arithmetic methods, sentinel errors |
| **Tester** | Qwen3.6-28B (local) | Table-driven test suite covering all edge cases |
| **Forensic** | Qwen3.6-28B (local) | Debug trace against spec |

## What's inside

- **Consumer-defined interface** — the Calculator interface lives in main.go, not in the package
- **Zero-value struct** — Calc{} is immediately usable, no constructor
- **Sentinel error** — ErrDivisionByZero for errors.Is() callers
- **ADR** — full rationale with 4 rejected alternatives documented in docs/

## Run

```bash
go test ./internal/calculator/ -v
```

See [agent-config](https://github.com/aligh5331/agent-config) for the full 5-agent workflow.
