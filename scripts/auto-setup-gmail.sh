#!/bin/bash

# Auto Gmail Setup for Docker
# Usage: ./scripts/auto-setup-gmail.sh

set -e

echo "🔧 Auto Gmail Setup for Docker"
echo "============================="

# Check if credentials.json exists
if [ ! -f "credentials.json" ]; then
    echo "❌ credentials.json tidak ditemukan!"
    echo "📝 Pastikan Anda memiliki credentials.json dari Google Cloud Console"
    echo "📖 Panduan: https://developers.google.com/gmail/api/quickstart/go"
    exit 1
fi

echo "✅ credentials.json ditemukan"

# Generate token jika belum ada
if [ ! -f "gmail/token.json" ]; then
    echo "📥 Generating new token..."

    # Build token generator
    echo "🔨 Building Gmail token generator..."
    go build -o bin/gmail-token-generator ./cmd/gmail-token-generator

    # Create gmail directory
    mkdir -p gmail

    # Run token generator
    echo "🚀 Starting token generation..."
    echo "📝 Follow instructions in your browser"
    echo ""
    ./bin/gmail-token-generator

    if [ ! -f "gmail/token.json" ]; then
        echo "❌ Token generation failed!"
        exit 1
    fi
else
    echo "✅ Existing token found at gmail/token.json"
fi

# Update .env dengan base64 token
echo "📝 Updating .env..."
TOKEN_BASE64=$(cat gmail/token.json | base64 -w 0)

# Create .env jika belum ada
if [ ! -f ".env" ]; then
    echo "📝 Creating .env file..."
    cp .env.example .env
fi

# Update atau tambahkan GMAIL_TOKEN_JSON_BASE64
if grep -q "GMAIL_TOKEN_JSON_BASE64=" .env; then
    # Update existing line
    if [[ "$OSTYPE" == "darwin"* ]]; then
        # macOS
        sed -i '' "s/GMAIL_TOKEN_JSON_BASE64=.*/GMAIL_TOKEN_JSON_BASE64=$TOKEN_BASE64/" .env
    else
        # Linux
        sed -i "s/GMAIL_TOKEN_JSON_BASE64=.*/GMAIL_TOKEN_JSON_BASE64=$TOKEN_BASE64/" .env
    fi
    echo "✅ Updated existing GMAIL_TOKEN_JSON_BASE64 in .env"
else
    # Add new line
    echo "" >> .env
    echo "# Gmail OAuth2 Token (auto-generated)" >> .env
    echo "GMAIL_TOKEN_JSON_BASE64=$TOKEN_BASE64" >> .env
    echo "✅ Added GMAIL_TOKEN_JSON_BASE64 to .env"
fi

echo ""
echo "🎉 Setup complete!"
echo ""
echo "📋 Next steps:"
echo "1. Review .env file if needed"
echo "2. Run: docker-compose up -d"
echo "3. Check logs: docker-compose logs -f app"
echo ""
echo "📖 For more info: docs/gmail-docker-setup.md"
