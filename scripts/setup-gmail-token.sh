#!/bin/bash

# Script untuk setup Gmail token dari environment variable
# Dijalankan di container untuk decode dan setup token

set -e

echo "🔧 Setting up Gmail token..."

# Check if GMAIL_TOKEN_JSON_BASE64 is provided
if [ ! -z "$GMAIL_TOKEN_JSON_BASE64" ]; then
    echo "📥 Decoding token from base64 environment variable..."

    # Decode base64 and save to file
    echo "$GMAIL_TOKEN_JSON_BASE64" | base64 -d > gmail/token.json

    echo "✅ Token decoded and saved to gmail/token.json"
    exit 0
fi

# Check if GMAIL_TOKEN_JSON is provided (plain JSON)
if [ ! -z "$GMAIL_TOKEN_JSON" ]; then
    echo "📥 Saving token from environment variable..."

    # Save JSON directly to file
    echo "$GMAIL_TOKEN_JSON" > gmail/token.json

    echo "✅ Token saved to gmail/token.json"
    exit 0
fi

# Check if token file already exists
if [ -f "gmail/token.json" ]; then
    echo "✅ Existing token file found at gmail/token.json"
    exit 0
fi

echo "⚠️  No Gmail token found!"
echo ""
echo "📋 To setup Gmail token, choose one of these methods:"
echo ""
echo "1️⃣  Using base64 environment variable:"
echo "   export GMAIL_TOKEN_JSON_BASE64=\$(cat gmail/token.json | base64 -w 0)"
echo ""
echo "2️⃣  Using JSON environment variable:"
echo "   export GMAIL_TOKEN_JSON=\$(cat gmail/token.json)"
echo ""
echo "3️⃣  Generate new token:"
echo "   ./gmail-token-generator"
echo ""
echo "4️⃣  Run the helper script on host:"
echo "   ./scripts/generate-gmail-token.sh"
echo ""
exit 1
