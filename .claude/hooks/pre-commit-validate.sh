#!/bin/bash
# Pre-commit gate: runs Go tests+vet and TypeScript tests+type-check for changed files.
# Outputs {"continue":false,"stopReason":"..."} to block the commit if any check fails.
ROOT=$(git rev-parse --show-toplevel 2>/dev/null)
[[ -z "$ROOT" ]] && exit 0

ERRORS=""

# Go: only if .go files are staged
if git diff --cached --name-only 2>/dev/null | grep -q '\.go$'; then
    MCP="$ROOT/mcp-server"
    if [[ -f "$MCP/go.mod" ]]; then
        OUT=$(cd "$MCP" && go test ./... 2>&1 && go vet ./... 2>&1)
        RC=$?
        if [[ $RC -ne 0 ]]; then
            ERRORS="Go tests/vet failed:\n$(echo "$OUT" | head -20)"
        fi
    fi
fi

# TypeScript: only if .ts files are staged
if git diff --cached --name-only 2>/dev/null | grep -q '\.ts$'; then
    SVC="$ROOT/chat-service"
    if [[ -f "$SVC/package.json" ]]; then
        OUT=$(cd "$SVC" && npm test -- --passWithNoTests 2>&1 | tail -15 && npx tsc --noEmit 2>&1 | head -10)
        RC=$?
        if [[ $RC -ne 0 ]]; then
            ERRORS="${ERRORS}\nTypeScript tests/type-check failed:\n$(echo "$OUT" | head -20)"
        fi
    fi
fi

if [[ -n "$ERRORS" ]]; then
    printf "$ERRORS" | head -50 | jq -Rs '{"continue":false,"stopReason":.}'
fi
exit 0
