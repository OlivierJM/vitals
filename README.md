# Vitals

A lightweight CLI tool for checking server health over SSH. It connects to your servers, collects system metrics, and optionally uses an LLM to analyze the results.

## Quick start

```bash
# Build it
go build -o vitals .

# Generate a config file
vitals config init
# This creates ~/.vitals.yaml - edit it with your server details

# See what's available
vitals skills list
vitals servers list

# Collect metrics from all your servers
vitals collect

# Collect from one server
vitals collect --server prod-web-1

# Get JSON instead of the colored table
vitals collect --output json
```

## Trying it locally

You don't need a remote server to try vitals. Spin up a local SSH container with Docker:

```bash
docker run -d --name vitals-test \
  -p 2222:22 \
  rastasheep/ubuntu-sshd:18.04
```

Then set up your config (`~/.vitals.yaml`):

```yaml
servers:
  - name: local-test
    host: localhost
    port: 2222
    user: root
    auth_type: password
    password: root

defaults:
  output: table
  skills: [metrics]
```

Now run it:

```bash
vitals collect
vitals collect --skill metrics,security,process
```

When you're done, clean up:

```bash
docker stop vitals-test && docker rm vitals-test
```

## Connecting to remote servers

Edit `~/.vitals.yaml` and add your servers. There are three ways to authenticate:

**SSH key** (most common):

```yaml
servers:
  - name: prod-web
    host: 203.0.113.10
    user: deploy
    auth_type: key
    key_path: ~/.ssh/id_rsa
```

**SSH agent** (if you use `ssh-agent`):

```yaml
servers:
  - name: prod-web
    host: 203.0.113.10
    user: deploy
    auth_type: agent
```

**Password** (use env vars to avoid hardcoding secrets):

```yaml
servers:
  - name: staging-db
    host: 10.0.0.5
    user: admin
    auth_type: password
    password: ${DB_SERVER_PASSWORD}
```

Then export the variable before running:

```bash
export DB_SERVER_PASSWORD=supersecret
vitals collect --server staging-db
```

You can define as many servers as you want. Running `vitals collect` without `--server` will connect to all of them.

## Built-in skills

Vitals ships with three skills that work without any LLM:

| Skill | What it checks |
|-------|---------------|
| `metrics` | CPU load, memory, disk usage, uptime, network I/O |
| `security` | Open ports, failed login attempts, SSH config |
| `process` | Top CPU/memory consumers, zombie processes |

Run a specific skill:

```bash
vitals collect --skill security
```

Run multiple:

```bash
vitals collect --skill metrics,process
```

## Custom skills (markdown files)

You can create your own skills as markdown files. Put them in `~/.vitals/skills/` (or change `skills_dir` in your config).

Example - create `~/.vitals/skills/nginx.md`:

```markdown
# Check Nginx Status

## Commands
- `systemctl status nginx`
- `nginx -t`
- `tail -20 /var/log/nginx/error.log`

## Analysis
Check if nginx is running and healthy. Look for:
- Service status (active/inactive/failed)
- Configuration test results
- Recent errors in the log

Flag as critical if the service is down or config test fails.
```

The format is simple:
- `# Title` becomes the skill name and description
- `## Commands` lists the shell commands to run (wrap each in backticks)
- `## Analysis` tells the LLM how to interpret the output (used with `vitals analyze`)

Now you can run it:

```bash
vitals collect --skill check-nginx-status
```

## LLM analysis

If you want vitals to explain what the numbers mean, you can connect an LLM. This is optional - the `collect` command works fine without it.

Add LLM config to `~/.vitals.yaml`:

```yaml
llm:
  provider: anthropic
  model: claude-sonnet-4-5-20250929
  api_key: ${ANTHROPIC_API_KEY}
```

Supported providers:

| Provider | Config |
|----------|--------|
| Anthropic (Claude) | `provider: anthropic` |
| OpenAI | `provider: openai` |
| OpenAI-compatible (Azure, DO Gradient, etc.) | `provider: openai` + `base_url: https://your-endpoint/v1` |
| Google Gemini | `provider: gemini` |

Then run:

```bash
export ANTHROPIC_API_KEY=sk-ant-...
vitals analyze
vitals analyze --question "why is memory usage so high?"
vitals analyze --skill check-nginx-status
```

The `analyze` command collects metrics first, then sends them to the LLM with any analysis instructions from your markdown skill files.

## Output formats

```bash
# Colored table with progress bars (default)
vitals collect

# JSON (pipe to jq, save to file, etc.)
vitals collect --output json
vitals collect -o json | jq '.[] | select(.SkillName == "metrics")'
```

Set the default in your config:

```yaml
defaults:
  output: table
```

## Full config reference

```yaml
servers:
  - name: prod-web-1          # name you use with --server
    host: 203.0.113.10         # hostname or IP
    port: 22                   # SSH port (default: 22)
    user: deploy               # SSH user
    auth_type: key             # "password", "key", or "agent"
    key_path: ~/.ssh/id_rsa    # path to private key (for auth_type: key)
    password: ${ENV_VAR}       # password (for auth_type: password)
    tags: [production, web]    # for your own organization

llm:
  provider: anthropic          # "anthropic", "openai", or "gemini"
  model: claude-sonnet-4-5-20250929
  api_key: ${ANTHROPIC_API_KEY}
  base_url:                    # only for OpenAI-compatible endpoints

defaults:
  output: table                # "table" or "json"
  skills: [metrics]            # skills to run when none specified

skills_dir: ~/.vitals/skills   # where to look for markdown skill files
```

## Building from source

```bash
git clone https://github.com/olivierjm/vitals.git
cd vitals
go build -o vitals .
```

Requires Go 1.24+.
