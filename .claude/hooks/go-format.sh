#!/bin/bash
# Auto-format Go file after write/edit
FILE=$(jq -r '.tool_input.file_path // .tool_response.filePath // empty' 2>/dev/null)
[[ "$FILE" == *.go && -f "$FILE" ]] && gofmt -w "$FILE" 2>/dev/null
exit 0
