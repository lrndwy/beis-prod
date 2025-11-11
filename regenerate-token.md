# Gmail Token Regeneration Instructions

## Problem
The current Gmail token was generated with only `gmail.GmailSendScope`, but the email service requires both `gmail.GmailSendScope` and `gmail.GmailReadonlyScope`.

## Solution
You need to manually regenerate the token with the correct scopes. Follow these steps:

### Option 1: Using the updated gmail.go script
1. Run the following command:
   ```bash
   go run gmail.go
   ```

2. Open the URL that appears in your browser
3. Authorize the application with both send and read permissions
4. Copy the authorization code from the browser
5. Paste it back into the terminal when prompted

### Option 2: Using the token generator
1. Run the following command:
   ```bash
   go run cmd/gmail-token-generator/main.go
   ```

2. Follow the same browser authorization process as above

### Option 3: Using the helper script
1. Run the following command:
   ```bash
   ./scripts/generate-gmail-token.sh
   ```

2. Follow the browser authorization process

## Verification
After generating the new token, verify it works by running:
```bash
go run cmd/server/main.go
```

The server should start without the "insufficient authentication scopes" error.

## What was changed
- Updated `gmail.go` to include both scopes: `gmail.GmailSendScope, gmail.GmailReadonlyScope`
- Updated `cmd/gmail-token-generator/main.go` to include both scopes
- The email service was already configured correctly with both scopes

## Backup
The original token has been backed up to `gmail/token.json.backup`
