package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/neysanfoo/zen/internal/ui"
)

var initCmd = &cobra.Command{
	Use:       "init <bash|zsh|fish>",
	Short:     "Print shell integration script",
	Long:      "Output shell setup code. Add to your shell config:\n  eval \"$(zen init zsh)\"",
	Args:      cobra.ExactArgs(1),
	ValidArgs: []string{"bash", "zsh", "fish"},
	RunE: func(_ *cobra.Command, args []string) error {
		switch args[0] {
		case "bash":
			fmt.Print(bashInit)
		case "zsh":
			fmt.Print(zshInit)
		case "fish":
			fmt.Print(fishInit)
		default:
			ui.Error("Unsupported shell: %s (use bash, zsh, or fish)", args[0])
			return fmt.Errorf("unsupported shell")
		}
		return nil
	},
}

const zshInit = `# Zen — Python virtual environment manager
# Add to ~/.zshrc:  eval "$(zen init zsh)"

zen() {
    # Pass-through: these commands don't need the eval wrapper
    case "$1" in
        init|completion|run)
            command zen "$@"
            return $?
            ;;
    esac

    local output
    output="$(ZEN_COLOR=1 ZEN_SHELL=1 command zen "$@")"
    local rc=$?

    local line
    while IFS= read -r line; do
        if [[ "$line" == __ZEN_EVAL__:* ]]; then
            eval "${line#__ZEN_EVAL__:}"
        elif [[ -n "$line" ]]; then
            printf '%s\n' "$line"
        fi
    done <<< "$output"

    return $rc
}

# Zsh completions
_zen() {
    local curcontext="$curcontext" state line ret=1
    typeset -A opt_args

    _arguments -C \
        '(-h --help)'{-h,--help}'[Show help]' \
        '1: :->cmds' \
        '*:: :->args' && ret=0

    case $state in
        cmds)
            local -a cmd_names=(config create dir info init list python remove run use)
            local -a cmd_display=(
                "config  -- Manage configuration"
                "create  -- Create a new environment"
                "dir     -- Print environments directory"
                "info    -- Show environment details"
                "init    -- Print shell integration"
                "list    -- List all environments"
                "python  -- List Python versions"
                "remove  -- Remove an environment"
                "run     -- Run a command inside an environment"
                "use     -- Activate an environment"
            )
            compadd -l -d cmd_display -V commands -- "${cmd_names[@]}" && ret=0
            local -a envs
            envs=(${(f)"$(command zen __complete_envs 2>/dev/null)"})
            (( ${#envs} )) && compadd -V environments -X '─────────────────────────────' -- "${envs[@]}" && ret=0
            ;;
        args)
            case $line[1] in
                use|remove|rm|delete|info)
                    local -a envs
                    envs=(${(f)"$(command zen __complete_envs 2>/dev/null)"})
                    (( ${#envs} )) && compadd -- "${envs[@]}" && ret=0
                    ;;
                run)
                    if (( CURRENT == 2 )); then
                        local -a envs
                        envs=(${(f)"$(command zen __complete_envs 2>/dev/null)"})
                        (( ${#envs} )) && compadd -- "${envs[@]}" && ret=0
                    elif (( CURRENT == 3 )); then
                        # Complete executables in the env's bin directory
                        local envdir
                        envdir="$(command zen dir 2>/dev/null)"
                        local bindir="$envdir/$words[2]/bin"
                        if [[ -d "$bindir" ]]; then
                            compadd -- "$bindir"/*(:t) && ret=0
                        fi
                    fi
                    ;;
                create)
                    _arguments \
                        '(-p --python)'{-p,--python}'[Python version]:version:' \
                        '(-r --requirements)'{-r,--requirements}'[Requirements file]:file:_files' && ret=0
                    ;;
                init)
                    compadd -- bash zsh fish && ret=0
                    ;;
                config)
                    case $CURRENT in
                        2) compadd -- get set && ret=0 ;;
                        3) compadd -- env_dir default_python && ret=0 ;;
                    esac
                    ;;
            esac
            ;;
    esac
    return ret
}
compdef _zen zen 2>/dev/null
zstyle ':completion:*:*:zen:*' menu yes select
`

const bashInit = `# Zen — Python virtual environment manager
# Add to ~/.bashrc:  eval "$(zen init bash)"

zen() {
    case "$1" in
        init|completion|run)
            command zen "$@"
            return $?
            ;;
    esac

    local output
    output="$(ZEN_COLOR=1 ZEN_SHELL=1 command zen "$@")"
    local rc=$?

    local line
    while IFS= read -r line; do
        if [[ "$line" == __ZEN_EVAL__:* ]]; then
            eval "${line#__ZEN_EVAL__:}"
        elif [[ -n "$line" ]]; then
            printf '%s\n' "$line"
        fi
    done <<< "$output"

    return $rc
}

# Bash completions
_zen_complete() {
    local cur="${COMP_WORDS[COMP_CWORD]}"
    local prev="${COMP_WORDS[COMP_CWORD-1]}"

    if [[ ${COMP_CWORD} -eq 1 ]]; then
        local commands="list create use remove rm run info dir init python config"
        local envs
        envs="$(command zen __complete_envs 2>/dev/null)"
        COMPREPLY=($(compgen -W "${commands} ${envs}" -- "${cur}"))
    elif [[ ${COMP_CWORD} -eq 2 ]]; then
        case "${prev}" in
            use|remove|rm|delete|info|run)
                local envs
                envs="$(command zen __complete_envs 2>/dev/null)"
                COMPREPLY=($(compgen -W "${envs}" -- "${cur}"))
                ;;
            create)
                COMPREPLY=($(compgen -W "-p --python -r --requirements" -- "${cur}"))
                ;;
            init)
                COMPREPLY=($(compgen -W "bash zsh fish" -- "${cur}"))
                ;;
            config)
                COMPREPLY=($(compgen -W "get set" -- "${cur}"))
                ;;
        esac
    fi
}
complete -F _zen_complete zen
`

const fishInit = `# Zen — Python virtual environment manager
# Add to ~/.config/fish/config.fish:  zen init fish | source

function zen
    if set -q argv[1]
        switch $argv[1]
            case init completion run
                command zen $argv
                return $status
        end
    end

    set -l tmpfile (mktemp)
    ZEN_COLOR=1 ZEN_SHELL=1 command zen $argv > $tmpfile
    set -l rc $status

    while read -l line
        if string match -q '__ZEN_EVAL__:*' -- $line
            eval (string replace '__ZEN_EVAL__:' '' -- $line)
        else if test -n "$line"
            echo $line
        end
    end < $tmpfile

    rm -f $tmpfile
    return $rc
end

# Fish completions
complete -c zen -e
complete -c zen -f
complete -c zen -n '__fish_use_subcommand' -a 'list' -d 'List all environments'
complete -c zen -n '__fish_use_subcommand' -a 'create' -d 'Create a new environment'
complete -c zen -n '__fish_use_subcommand' -a 'use' -d 'Activate an environment'
complete -c zen -n '__fish_use_subcommand' -a 'remove' -d 'Remove an environment'
complete -c zen -n '__fish_use_subcommand' -a 'run' -d 'Run command in environment'
complete -c zen -n '__fish_use_subcommand' -a 'info' -d 'Show environment details'
complete -c zen -n '__fish_use_subcommand' -a 'dir' -d 'Print environments directory'
complete -c zen -n '__fish_use_subcommand' -a 'init' -d 'Shell integration setup'
complete -c zen -n '__fish_use_subcommand' -a 'python' -d 'List Python versions'
complete -c zen -n '__fish_use_subcommand' -a 'config' -d 'Manage configuration'
complete -c zen -n '__fish_use_subcommand' -a "(command zen __complete_envs 2>/dev/null)"
complete -c zen -n '__fish_seen_subcommand_from use remove rm delete info run' -a "(command zen __complete_envs 2>/dev/null)"
complete -c zen -n '__fish_seen_subcommand_from init' -a 'bash zsh fish'
complete -c zen -n '__fish_seen_subcommand_from config' -a 'get set'
complete -c zen -n '__fish_seen_subcommand_from create' -s p -l python -d 'Python version'
complete -c zen -n '__fish_seen_subcommand_from create' -s r -l requirements -d 'Requirements file' -F
`
