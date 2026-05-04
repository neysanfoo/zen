# Zen

## Install

Requires [Go 1.22+](https://go.dev/dl/).

```bash
git clone https://github.com/neysanfoo/zen.git
cd zen
bash install.sh
```

This builds the binary, installs it to `~/.local/bin`, and adds shell integration to your shell config.

Or install manually:

```bash
make install
# Then add to ~/.zshrc (or ~/.bashrc):
eval "$(zen init zsh)"
```

Restart your shell after installing.

## Quick start

```bash
zen myproject           # Create + activate (or activate if it exists)
zen                     # List all environments
deactivate              # Leave the current environment
```

That's it. `zen <name>` is the only command most people need.

## Commands

```bash
zen                              # List all environments
zen <name>                       # Smart: create+activate or just activate
zen create <name> [-p ver]       # Create without activating
zen use <name>                   # Activate an existing environment
zen remove <name>                # Delete an environment
zen run <name> <cmd...>          # Run a command inside an env without activating
zen info <name>                  # Show Python version, package count, size
```

### Python version

```bash
zen python                       # List all Python versions found on your system
zen create myenv -p 3.11         # Create with a specific Python version
zen create myenv -p python3.12   # Or specify the binary name
zen create myenv -p /usr/bin/python3  # Or a full path
```

Zen searches PATH, Homebrew, and pyenv for available Python installations.

### Run without activating

```bash
zen run myenv python script.py       # Run a script
zen run myenv pip install requests   # Install a package
zen run myenv pytest -v              # Run tests
```

### Requirements

```bash
zen create myenv -r requirements.txt            # Install deps after creating
zen create myenv -p 3.12 -r requirements.txt    # Version + deps
```

### Configuration

```bash
zen config                              # Show current config
zen config set default_python 3.12      # Set default Python version
zen config set env_dir ~/my-envs        # Change where envs are stored
zen dir                                 # Print environments directory
```

Config is stored at `~/.config/zen/config.json`. Environments are stored in `~/.zen/` by default.

## Shell support

Zen supports **bash**, **zsh**, and **fish** with full tab completion.

```bash
# zsh (~/.zshrc)
eval "$(zen init zsh)"

# bash (~/.bashrc)
eval "$(zen init bash)"

# fish (~/.config/fish/config.fish)
zen init fish | source
```
