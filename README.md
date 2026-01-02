# sconf

A simple CLI tool to display SSH configuration with support for `Include` directives.

## Features

- Parses `~/.ssh/config` and follows `Include` directives
- Shows which file each `Host`/`Match` block comes from
- Supports both summary and verbose output modes
- Handles glob patterns in Include paths

## Installation

```bash
go install sconf@latest
```

Or build from source:

```bash
git clone https://github.com/yourusername/ssh-config-show.git
cd ssh-config-show
go build -o sconf .
```

## Usage

```bash
# Show all hosts (summary mode)
sconf

# Show all hosts with options (verbose mode)
sconf --verbose

# Parse a specific config file
sconf /path/to/config
```

### Example Output

**Summary mode:**
```
~/.ssh/config : Host github.com
~/.ssh/config.d/work.conf : Host work-*
~/.ssh/config.d/personal.conf : Host personal-server
```

**Verbose mode (`--verbose`):**
```
~/.ssh/config : Host github.com HostName github.com User git IdentityFile ~/.ssh/id_ed25519
~/.ssh/config.d/work.conf : Host work-* User admin ProxyJump bastion
```

## License

MIT
