#!/bin/bash
# Build-check after Go file edit — exits 2 to wake Claude on errors (asyncRewake)
FILE=$(jq -r '.tool_input.file_path // .tool_response.filePath // empty' 2>/dev/null)
[[ "$FILE" == *.go ]] || exit 0

# Walk up from edited file to find go.mod root
DIR=$(dirname "$FILE")
while [[ "$DIR" != "/" && ! -f "$DIR/go.mod" ]]; do
    DIR=$(dirname "$DIR")
done
[[ -f "$DIR/go.mod" ]] || exit 0

OUT=$(cd "$DIR" && go build ./... 2>&1)
[[ -z "$OUT" ]] && exit 0

echo "[go build] Errors in $(basename "$DIR"):"
echo "$OUT" | head -30
exit 2
