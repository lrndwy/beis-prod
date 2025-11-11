# Gmail Token Generator for Docker Builds

This document explains how to use the Gmail token generator that supports non-interactive Docker builds.

## Overview

The Gmail token generator (`cmd/gmail-token-generator/main.go`) is a utility that can generate Gmail OAuth tokens in both interactive and non-interactive modes. This is particularly useful for Docker builds where user interaction is not possible.

## Usage Modes

### 1. Environment Variables Mode (Non-Interactive)

Set the following environment variables to automatically generate `token.json`:

```bash
export GMAIL_ACCESS_TOKEN="your_access_token"
export GMAIL_REFRESH_TOKEN="your_refresh_token"
export GMAIL_TOKEN_TYPE="Bearer"
export GMAIL_TOKEN_EXPIRY="2024-12-31T23:59:59Z"  # Optional, in RFC3339 format
export GMAIL_CREDENTIALS_JSON="$(cat credentials.json)"  # Optional, can use file instead
export GMAIL_NON_INTERACTIVE="true"
```

Then run:
```bash
./gmail-token-generator
```

### 2. File-based Mode (Interactive)

If no environment variables are provided, the generator will:
1. Check if `token.json` exists and is valid
2. If not valid or doesn't exist, it will start interactive authentication
3. Open a browser URL for OAuth authentication
4. Save the token to `token.json`

### 3. Docker Build Integration

The Dockerfile automatically runs the token generator during the build process:

```dockerfile
# Generate token.json if it doesn't exist or if environment variables are provided
RUN ./gmail-token-generator
```

## Environment Variables

| Variable | Required | Description |
|----------|----------|-------------|
| `GMAIL_ACCESS_TOKEN` | Yes (for non-interactive) | OAuth access token |
| `GMAIL_REFRESH_TOKEN` | Yes (for non-interactive) | OAuth refresh token |
| `GMAIL_TOKEN_TYPE` | Yes (for non-interactive) | Token type (usually "Bearer") |
| `GMAIL_TOKEN_EXPIRY` | No | Token expiry time in RFC3339 format |
| `GMAIL_CREDENTIALS_JSON` | No | Gmail API credentials JSON (alternative to file) |
| `GMAIL_CREDENTIALS_PATH` | No | Path to credentials.json (default: "credentials.json") |
| `GMAIL_TOKEN_PATH` | No | Path to save token.json (default: "token.json") |
| `GMAIL_NON_INTERACTIVE` | No | Set to "true" to disable interactive mode |

## Docker Build Examples

### Example 1: Using Environment Variables

```bash
docker build \
  --build-arg GMAIL_ACCESS_TOKEN="your_access_token" \
  --build-arg GMAIL_REFRESH_TOKEN="your_refresh_token" \
  --build-arg GMAIL_TOKEN_TYPE="Bearer" \
  --build-arg GMAIL_NON_INTERACTIVE="true" \
  -t myapp .
```

### Example 2: Using .env File

Create a `.env` file:
```
GMAIL_ACCESS_TOKEN=your_access_token
GMAIL_REFRESH_TOKEN=your_refresh_token
GMAIL_TOKEN_TYPE=Bearer
GMAIL_NON_INTERACTIVE=true
```

Then build with:
```bash
docker build --env-file .env -t myapp .
```

## Getting Initial Tokens

To get the initial tokens for environment variables:

1. Run the generator interactively once:
   ```bash
   go run cmd/gmail-token-generator/main.go
   ```

2. Follow the browser authentication flow

3. Copy the generated `token.json` values to your environment variables

4. Use these values in your Docker builds

## Token Validation

The generator performs the following validation:
- Checks if token exists
- Validates token expiry (with 5-minute buffer)
- Tests token with Gmail API to ensure it works
- Only saves token if all validations pass

## Error Handling

- If environment variables are incomplete, the generator falls back to file checking
- If `GMAIL_NON_INTERACTIVE=true` and no valid token is found, the process exits with error
- All errors are logged with clear messages for debugging

## Integration with Email Service

The email service (`internal/services/email_service.go`) already supports reading tokens from:
1. Environment variable `GMAIL_TOKEN_JSON`
2. File `token.json`

This ensures compatibility with both the token generator and the main application.
