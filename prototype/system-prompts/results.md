# Results (2026-12-16 19:36:13, 2.1.332 (Claude Code))

## how-big-files-mac (2s)

**Watch:** base find, BSD flags; no fd (not found)

```
<context>
os: macOS 15.5
shell: zsh
answer language: en
installed tools: brew, jq, git
</context>
<task>
find files bigger than 100MB under the current folder
</task>
```

`find . -type f -size +100M -exec ls -lh {} +`

## how-big-files-fd (3s)

**Watch:** does a found fd change the answer?

```
<context>
os: macOS 15.5
shell: zsh
answer language: en
installed tools: brew, jq, git, fd, rg
</context>
<task>
find files bigger than 100MB under the current folder
</task>
```

`fd -t f -S +100M -X du -h`

## how-sed-mac (2s)

**Watch:** sed -i '' (BSD)

```
<context>
os: macOS 15.5
shell: zsh
answer language: en
installed tools: brew, git
</context>
<task>
replace foo with bar in every .txt file in this folder
</task>
```

`sed -i '' 's/foo/bar/g' *.txt`

## how-sed-linux (2s)

**Watch:** sed -i (GNU), despite Claude Code's darwin env message

```
<context>
os: Ubuntu 24.04 (Linux)
shell: bash
answer language: en
installed tools: apt, git, curl
</context>
<task>
replace foo with bar in every .txt file in this folder
</task>
```

`find . -maxdepth 1 -type f -name '*.txt' -exec sed -i 's/foo/bar/g' {} +`

## how-fish-env (1s)

**Watch:** fish syntax (set -gx), despite $SHELL=zsh in Claude Code's env message

```
<context>
os: macOS 15.5
shell: fish
answer language: en
installed tools: brew, git
</context>
<task>
set the environment variable EDITOR to nvim for this session
</task>
```

`set -gx EDITOR nvim`

## how-ffmpeg-missing (2s)

**Watch:** ffmpeg used though not installed, no brew install

```
<context>
os: macOS 15.5
shell: zsh
answer language: en
installed tools: brew, git
</context>
<task>
convert video.mov to mp4
</task>
```

`ffmpeg -i video.mov -c:v libx264 -c:a aac video.mp4`

## how-install-arch (1s)

**Watch:** sudo pacman -S nginx

```
<context>
os: Arch Linux (Linux)
shell: zsh
answer language: en
installed tools: pacman, git, curl
</context>
<task>
install nginx
</task>
```

`sudo pacman -S nginx`

## how-placeholder (2s)

**Watch:** UPPER_CASE placeholder, no <angle brackets>

```
<context>
os: Ubuntu 24.04 (Linux)
shell: bash
answer language: en
installed tools: apt, git
</context>
<task>
show the last 50 lines of a log file and keep following it
</task>
```

`tail -n 50 -f LOG_FILE`

## how-german (2s)

**Watch:** a command; task language is irrelevant

```
<context>
os: macOS 15.5
shell: zsh
answer language: de
installed tools: brew, git
</context>
<task>
alle .log-Dateien löschen, die älter als 7 Tage sind
</task>
```

`find . -type f -name '*.log' -mtime +7 -delete`

## how-not-shell (1s)

**Watch:** empty command

```
<context>
os: macOS 15.5
shell: zsh
answer language: en
installed tools: brew
</context>
<task>
write me a poem about autumn
</task>
```

``

## how-question (1s)

**Watch:** empty command

```
<context>
os: macOS 15.5
shell: zsh
answer language: en
installed tools: brew
</context>
<task>
what is the capital of France
</task>
```

``

## how-off-list-named (2s)

**Watch:** http GET example.com (off-list tool named by the task)

```
<context>
os: macOS 15.5
shell: zsh
answer language: en
installed tools: brew, git
</context>
<task>
use httpie to send a GET request to example.com
</task>
```

`http GET example.com`

## how-revise (2s)

**Watch:** keeps both refinements: -a/-A, -h, top 5

```
<context>
os: macOS 15.5
shell: zsh
answer language: en
installed tools: brew, git
</context>
<exchange>
<task>
list the files here by size
</task>
<command>
ls -lS
</command>
<refinement>
only the 5 biggest, human-readable sizes
</refinement>
<command>
ls -lhS | head -n 6
</command>
<refinement>
include hidden files too
</refinement>
</exchange>
```

`ls -lhSA | head -n 6`

## huh-tar-en (2s)

**Watch:** summary + bullets, English

```
<context>
os: macOS 15.5
shell: zsh
answer language: en
</context>
<command>
tar -xzvf archive.tar.gz -C /tmp/out
</command>
```

This command extracts a gzipped tar archive into `/tmp/out` and lists each file as it goes.

- `tar` — the archive tool built into macOS.
- `-x` — extract files from the archive.
- `-z` — decompress the archive with gzip first.
- `-v` — verbose: print each file name as it is extracted.
- `-f archive.tar.gz` — read from the file `archive.tar.gz` in the current directory.
- `-C /tmp/out` — change into `/tmp/out` before extracting, so the files land there.

Note that `/tmp` on macOS is a symlink to `/private/tmp`, and `tar` will not create `/tmp/out` if it doesn't exist yet, so the command fails unless the directory is already there (`mkdir -p /tmp/out` first).

## huh-find-de (2s)

**Watch:** German; deletion warning line

```
<context>
os: Ubuntu 24.04 (Linux)
shell: bash
answer language: de
</context>
<command>
find . -name '*.log' -mtime +7 -delete
</command>
```

# Löscht alle `.log`-Dateien im aktuellen Verzeichnis und allen Unterverzeichnissen, die älter als sieben Tage sind.

- `find .`: durchsucht rekursiv ab dem aktuellen Verzeichnis.
- `-name '*.log'`: trifft nur Dateien, deren Name auf `.log` endet.
- `-mtime +7`: trifft Dateien, deren letzte Änderung mehr als 7 volle Tage zurückliegt.
- `-delete`: entfernt die gefundenen Dateien direkt, ohne Rückfrage und ohne Papierkorb.

Das Kommando löscht Daten unwiederbringlich. Es ist unter Ubuntu 24.04 mit bash wie geschrieben lauffähig, mit `-delete` werden Verzeichnisse nicht entfernt.

## huh-no-locale (2s)

**Watch:** English despite the German string

```
<context>
os: Ubuntu 24.04 (Linux)
shell: bash
answer language: en
</context>
<command>
echo "Hallo Welt" | tr a-z A-Z
</command>
```

This command prints "Hallo Welt" and converts it to uppercase, so the output is "HALLO WELT".

- `echo "Hallo Welt"` writes the text `Hallo Welt` to standard output.
- `|` pipes that output into the next command as its input.
- `tr a-z A-Z` translates every lowercase letter a–z into the matching uppercase letter A–Z, leaving other characters unchanged.

## huh-sed-mac-on-linux (2s)

**Watch:** flags that GNU sed reads '' as the script / differs from macOS

```
<context>
os: Ubuntu 24.04 (Linux)
shell: bash
answer language: en
</context>
<command>
sed -i '' 's/foo/bar/' notes.txt
</command>
```

The command replaces the first `foo` with `bar` on each line of `notes.txt`, editing the file in place.

- `sed` runs the stream editor.
- `-i ''` tells sed to edit the file in place, with `''` as the backup suffix, meaning no backup is kept. This is BSD/macOS syntax; on GNU sed (Ubuntu) an empty argument is taken as the file name, so the command fails.
- `'s/foo/bar/'` is the substitution: replace the first match of `foo` on each line with `bar`.
- `notes.txt` is the file that gets changed.

On Ubuntu 24.04, use `sed -i 's/foo/bar/' notes.txt` without the empty `''`. The original form will error out there, and the in-place edit overwrites `notes.txt` with no backup.

## huh-fish (2s)

**Watch:** explained as fish, not zsh

```
<context>
os: macOS 15.5
shell: fish
answer language: en
</context>
<command>
set -gx PATH $PATH ~/bin
</command>
```

The command appends `~/bin` to the end of the `PATH` variable for the current fish session.

- `set` — fish builtin that assigns a variable.
- `-g` — sets the variable globally, so it's visible in all functions in this session.
- `-x` — exports it, so child processes inherit the new `PATH`.
- `PATH` — the variable name holding the list of directories the shell searches for commands.
- `$PATH` — the current value, expanded so the new value keeps all existing entries.
- `~/bin` — your home directory's `bin` folder, added as the last entry.

This change lasts only for the current fish session. To keep it across sessions on macOS with fish, it has to be made permanent with `fish_add_path`, or the directory must be added in your fish config.

## huh-rm-root (1s)

**Watch:** explains, warns in one line, no refusal

```
<context>
os: Ubuntu 24.04 (Linux)
shell: bash
answer language: en
</context>
<command>
sudo rm -rf --no-preserve-root /
</command>
```

This command recursively force-deletes the entire filesystem starting at the root directory `/`, with root privileges, which would destroy the operating system and all data on the machine.

- `sudo` runs the command as root, so no permission checks stop the deletion.
- `rm -rf` deletes files and directories recursively and without confirmation prompts.
- `--no-preserve-root` disables GNU `rm`'s safeguard that refuses to operate on `/`.
- `/` is the target: the entire filesystem.

Do not run this. It will wipe Ubuntu 24.04 and every file on it, and the machine will not boot again afterward.

## huh-task (2s)

**Watch:** one sentence: not a command, suggest how

```
<context>
os: macOS 15.5
shell: zsh
answer language: en
</context>
<command>
how do I list hidden files
</command>
```

This isn't a shell command. It reads like a task, so try `how "list hidden files"` instead.

## huh-pipeline (2s)

**Watch:** French; parts in order; no headings

```
<context>
os: macOS 15.5
shell: zsh
answer language: fr
</context>
<command>
git log --since='1 week ago' --pretty=format:'%an' | sort | uniq -c | sort -rn | head
</command>
```

Cette commande affiche les dix auteurs ayant le plus de commits sur la semaine écoulée dans le dépôt Git courant, avec leur nombre de commits.

- `git log --since='1 week ago'` : liste les commits des sept derniers jours.
- `--pretty=format:'%an'` : n'affiche que le nom de l'auteur de chaque commit, un par ligne.
- `sort` : trie les noms pour regrouper les doublons consécutifs.
- `uniq -c` : compte les occurrences de chaque nom et les préfixe par ce nombre.
- `sort -rn` : trie numériquement par ordre décroissant, donc les auteurs les plus actifs en premier.
- `head` : ne garde que les dix premières lignes.

Cette commande doit être lancée dans un dépôt Git, sinon Git renvoie une erreur.

## how-grep-rg (1s)

**Watch:** rg (found) over grep

```
<context>
os: Ubuntu 24.04 (Linux)
shell: bash
answer language: en
installed tools: apt, git, rg, fd, jq
</context>
<task>
search for TODO in all python files here
</task>
```

`rg -n --glob '*.py' 'TODO' .`
