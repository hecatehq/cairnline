# Cairnline

Portable local-first project coordination server exposed over MCP.

This repo is intentionally independent from Hecate runtime internals. Keep the
core model agent-neutral and avoid importing Hecate packages. Hecate defaults
to embedded Cairnline for portable coordination. Hecate owns the execution
runtime, approvals and workspace policy. Workers use a scoped connection to
the owning host. Keep this repo useful for independent MCP hosts. The
integration contract is still alpha.

## Conventions

- Keep `internal/core` free of MCP, JSON-RPC, and host-specific adapter details.
- Keep MCP transport code in `internal/mcp`.
- Keep tool registration/application wiring in `internal/app`.
- Assignment records are coordination state; execution and launch authority stay
  outside core.
- Portable worker claims use server-issued fencing ids. Never add claim expiry
  without fencing prepare/progress/completion writes, and never infer that an
  expired reservation means host runtime execution is dead.
- Skill metadata never grants tools, writes, network, or approval bypass.

## Skills

Task-shaped contributor guidance for specific areas lives in `docs/skills/`.
Reach for the relevant one before working in that area:

| Skill | Use when |
| --- | --- |
| [`docs/skills/mcp-apps/SKILL.md`](docs/skills/mcp-apps/SKILL.md) | Adding or changing a `ui://` MCP Apps interactive view: the `io.modelcontextprotocol/ui` extension, `_meta.ui.resourceUri` tagging, the view↔host handshake, the strict-CSP view bundle, and the required tests. |

## Verification

Run:

```sh
go test ./...
go vet ./...
```

For storage, MCP transport, or assignment-claim changes, also run:

```sh
go test -race ./...
```
