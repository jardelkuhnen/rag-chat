#!/bin/bash
# TypeScript type-check after .ts file edit — exits 2 to wake Claude on errors (asyncRewake)
FILE=$(jq -r '.tool_input.file_path // .tool_response.filePath // empty' 2>/dev/null)
[[ "$FILE" == *.ts ]] || exit 0

# Extract chat-service root from the absolute file path
SVC=$(echo "$FILE" | sed 's|\(.*chat-service\)/.*|\1|')
[[ -n "$SVC" && -f "$SVC/package.json" ]] || exit 0

OUT=$(cd "$SVC" && npx tsc --noEmit 2>&1 | head -30)
[[ -z "$OUT" ]] && exit 0

echo "[tsc] TypeScript errors:"
echo "$OUT"
exit 2
