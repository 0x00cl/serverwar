# Blocked Words Configuration

This directory contains configuration files for username validation.

## blocked_words.json

This file contains lists of blocked usernames and words that are not allowed in player usernames.

### Setup

1. Copy the example file:
   ```bash
   cp config/blocked_words.json.example config/blocked_words.json
   ```

2. Edit `config/blocked_words.json` to customize the blocked words list

3. The file is automatically excluded from git via `.gitignore`

### File Format

```json
{
  "blocked_usernames": [
    "exact_username_1",
    "exact_username_2"
  ],
  "blocked_words": [
    "word1",
    "word2"
  ]
}
```

- `blocked_usernames`: Exact matches - these usernames are completely blocked
- `blocked_words`: Partial matches - usernames containing these words are blocked

### Configuration

The path to this file can be configured via the `SECURITY_BLOCKED_WORDS_FILE` environment variable:

```bash
export SECURITY_BLOCKED_WORDS_FILE=config/blocked_words.json
```

Default value: `config/blocked_words.json`

### Behavior

- If the file doesn't exist, no words are blocked (empty lists)
- The file is loaded at service startup
- Changes require a service restart to take effect
- All matching is case-insensitive
