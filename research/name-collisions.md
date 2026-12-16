# Do the names `how` and `huh` collide with existing tools?

Research for [#8](https://github.com/abduelhamit/how-huh/issues/8). Sources read on 2026-12-16.

Every claim is tagged **[verified]** (read from the cited primary source or observed locally) or **[inference]** (my
reading, not stated by a source).

## Answer

Neither name is a shell builtin, keyword, default alias, or default function in zsh, bash, fish, oh-my-zsh, or prezto,
and neither ships with macOS. Neither is in Homebrew core (formula, cask, or any installed executable), Debian stable or
testing, current Ubuntu, Arch's official repos, or Nixpkgs. Every collision found is a small third-party project
that a user would have to install deliberately.

| Name | Collision | Where | Reach | Severity for our binary on PATH |
| --- | --- | --- | --- | --- |
| `how` | `how-cli` (patrykgruszka): Go AI CLI that suggests shell commands; installs `/usr/bin/how` | AUR `how-cli`, `how-cli-bin` | 0 and 1 AUR votes, 1 GitHub star | Low on PATH. Same niche, so a naming-confusion risk. |
| `how` | `how` (saeziae): bash + ollama "AI assistant in command line"; installs `/usr/bin/how` | AUR `how` | 0 votes, 0 stars | Low. **The AUR package name `how` is taken.** |
| `how` | `how` (connorgannaway): Go "AI-powered terminal command assistant" | Personal Homebrew tap `connorgannaway/tap` | 1 star; release assets need a GitHub token | Negligible |
| `how` | `how` (chenjiandongx): Linux-command cheat sheet; `console_scripts` entry `how` | PyPI `how` | 128 stars, about 119 downloads/month, last push 2020 | Low |
| `how` | `how` (George-Miao): "How was a command installed?"; binary `how` | crates.io `how` | 2 stars, 12 recent downloads | Negligible |
| `huh` | `huh` (surajssc1232): Rust CLI, Gemini-powered analysis of the last shell command | crates.io `huh` (binary `huh`) | 44 stars, 9,137 total and 30 recent downloads | Low on PATH. **Same niche as our `huh`, so a naming-confusion risk.** |
| `huh` | `orville-write`'s `huh` ("redisplay last telegram received"): `/usr/bin/huh` | Ubuntu 20.04 and older; Debian until 2020 | Debian popcon: 2 installs | Low. Only a packaging conflict if we ship a `.deb` that targets Ubuntu 20.04. |
| `huh` | `huh` (stojanovic): random BOFH excuses; npm `bin: huh` | npm `huh` | 298 downloads/month, last publish 2022 | Negligible |
| `huh` | charmbracelet/huh: **Go library**, no binary | Go module; Debian/Ubuntu `golang-*-huh-dev` | 7.3k stars | **None on PATH.** Search and SEO noise only. See below. |

**Bottom line [inference]:** keep both names. Nothing a typical macOS or Linux user has installed will shadow, or be
shadowed by, a `how` or `huh` on PATH. What does change: (1) on the AUR, publish under another package name (for
example `how-huh`) with `conflicts=('how' 'how-cli' 'how-cli-bin')`. (2) Expect discoverability competition from
other small AI "how"/"huh" CLIs, and from charmbracelet/huh in any search for "go huh".

## Package managers

### Homebrew

- [verified] `https://formulae.brew.sh/api/formula/how.json`, `…/formula/huh.json`, `…/cask/how.json`, and
  `…/cask/huh.json` all return HTTP 404 ([Formulae API](https://formulae.brew.sh/docs/api/)).
- [verified] No formula has `how` or `huh` as a name, alias, or old name in
  [`formula.json`](https://formulae.brew.sh/api/formula.json) (8,786 formulae). Closest: `howdoi`.
- [verified] No formula installs an executable named `how` or `huh`, according to Homebrew's executables index
  [`api/internal/executables.txt`](https://formulae.brew.sh/api/internal/executables.txt) (8,678 formulae). That index
  backs `brew which-formula`; it moved from the
  [archived command-not-found tap](https://github.com/Homebrew/homebrew-command-not-found) into Homebrew/brew.
- [verified] No cask in [`cask.json`](https://formulae.brew.sh/api/cask.json) has a `binary` artifact that targets
  `how` or `huh`.
- [verified] Taps: GitHub code search for `Formula/how.rb` and `Formula/huh.rb` found only
  [`connorgannaway/homebrew-tap` `Formula/how.rb`](https://github.com/connorgannaway/homebrew-tap/blob/master/Formula/how.rb)
  ("AI-powered terminal command assistant", v0.1.1, `bin.install "how"`, downloads need `HOMEBREW_GITHUB_API_TOKEN`).
  Its source, [connorgannaway/how](https://github.com/connorgannaway/how), has 1 star.
  [charmbracelet/homebrew-tap](https://github.com/charmbracelet/homebrew-tap/tree/main/Formula) has no `huh` formula.
  - [inference] Code search only covers indexed public repos, so this is not exhaustive for taps. It would surface any
    notable tap.

### Debian and Ubuntu

- [verified] No binary package is named exactly `how` or `huh`
  ([Debian how](https://packages.debian.org/search?keywords=how&searchon=names&exact=1&suite=all&section=all),
  [Debian huh](https://packages.debian.org/search?keywords=huh&searchon=names&exact=1&suite=all&section=all),
  [Ubuntu how](https://packages.ubuntu.com/search?keywords=how&searchon=names&exact=1&suite=all&section=all),
  [Ubuntu huh](https://packages.ubuntu.com/search?keywords=huh&searchon=names&exact=1&suite=all&section=all)).
  Substring matches for `huh` are only the Go library packages `golang-github-charmbracelet-huh-dev` and
  `golang-charm-huh-v2-dev`.
- [verified] No file named `how` exists in Debian sid or in Ubuntu noble or jammy, according to the contents search
  ([Debian sid](https://packages.debian.org/search?searchon=contents&keywords=how&mode=exactfilename&suite=sid&arch=any)).
- [verified] No file named `huh` exists in Debian bookworm or trixie, or in Ubuntu noble or jammy
  ([trixie](https://packages.debian.org/search?searchon=contents&keywords=huh&mode=exactfilename&suite=trixie&arch=any)).
- [verified] `/usr/bin/huh` belongs to **`orville-write`**, a `write(1)` replacement. Its `huh` "redisplay[s] last
  telegram received" ([Ubuntu focal manpage](https://manpages.ubuntu.com/manpages/focal/man1/huh.1.html)).
  - It was "Removed 2.55-3 from unstable" on 2020-06-03 and "REMOVED from testing" on 2020-06-05
    ([tracker](https://tracker.debian.org/pkg/orville-write)). The sid and bullseye contents indexes still list the
    file. [inference] They are stale, since the package search finds no `orville-write` in any current suite.
  - Launchpad lists it as published in Ubuntu precise, trusty, xenial, bionic, and **focal (20.04)**
    ([Launchpad API](https://api.launchpad.net/1.0/ubuntu/+archive/primary?ws.op=getPublishedSources&source_name=orville-write&exact_match=true&status=Published)).
  - Popcon: 2 installs, "Not in sid" ([popcon by_inst](https://popcon.debian.org/by_inst)).

### Arch Linux and AUR

- [verified] No official package is named `how` or `huh`
  ([how](https://archlinux.org/packages/search/json/?name=how), [huh](https://archlinux.org/packages/search/json/?name=huh)).
- [verified] AUR `how` exists: "AI assistant in command line" by saeziae, 0 votes. Its
  [PKGBUILD](https://aur.archlinux.org/cgit/aur.git/plain/PKGBUILD?h=how) runs
  `install -Dm755 -t "$pkgdir/usr/bin/" how` ([AUR RPC](https://aur.archlinux.org/rpc/v5/info?arg[]=how);
  [upstream](https://github.com/saeziae/how), 0 stars).
- [verified] AUR `how-cli` (0 votes) and `how-cli-bin` (1 vote) package
  [patrykgruszka/how-cli](https://github.com/patrykgruszka/how-cli) (1 star). Both install `/usr/bin/how`
  ([PKGBUILD](https://aur.archlinux.org/cgit/aur.git/plain/PKGBUILD?h=how-cli),
  [PKGBUILD](https://aur.archlinux.org/cgit/aur.git/plain/PKGBUILD?h=how-cli-bin)). Upstream describes it as a Go
  tool that helps "remember shell commands. Just ask it `how` to do something", which is our `how`'s exact niche.
- [verified] No AUR package is named `huh` ([AUR search](https://aur.archlinux.org/rpc/v5/search/huh?by=name)).
  Substring matches: only `huhnitor`.
- Not checked: files shipped by official Arch packages under other names. `pacman -F` was not available here.
  [inference] Unlikely, given Debian and Homebrew are clean.

### Nixpkgs

- [verified] `pkgs/by-name/ho/` holds `howard-hinnant-date`, `howdy`, and `howl`, and has no `how`. There is no `hu/huh`
  ([nixpkgs by-name](https://github.com/NixOS/nixpkgs/tree/master/pkgs/by-name)).
- [verified] GitHub code search in NixOS/nixpkgs finds no `pname = "how"`, `pname = "huh"`, `mainProgram = "how"`,
  `mainProgram = "huh"`, `$out/bin/how`, or `$out/bin/huh`.
- [verified] [search.nixos.org (unstable)](https://search.nixos.org/packages?channel=unstable&query=huh) returns only
  fuzzy matches (`hub`, `hut`, `heh`, and others) for `huh`, and ranks `howl` first for
  [`how`](https://search.nixos.org/packages?channel=unstable&query=how). [inference] An exact `how` would rank first.

### Go modules (pkg.go.dev)

- [verified] **charmbracelet/huh** ([repo](https://github.com/charmbracelet/huh), 7,306 stars;
  [pkg.go.dev](https://pkg.go.dev/github.com/charmbracelet/huh); v2 at
  [`charm.land/huh/v2`](https://pkg.go.dev/charm.land/huh/v2)) is a library for terminal forms. It has no `cmd/`
  directory, and its [`.goreleaser.yml`](https://github.com/charmbracelet/huh/blob/main/.goreleaser.yml) only includes
  Charm's `goreleaser-lib.yaml`. It ships no binary.
- How much charmbracelet/huh matters [inference]:
  - **PATH:** not at all.
  - **Go code:** only if we import it into a package that is itself named `huh`, which would need an import alias.
    `package main` under `cmd/huh` has no conflict.
  - **Discoverability:** searches for "huh go", "huh cli", or `brew search huh` will surface Charm's library and its
    forks first. Several pkg.go.dev results for `huh` are forks of it (for example `github.com/leandergangso/huh`
    and `github.com/speakeasy-api/huh`).
  - **Future risk:** if Charm ever ships a `huh` CLI, it would be well known. Today their forms CLI is `gum`
    ([tap](https://github.com/charmbracelet/homebrew-tap/tree/main/Formula)).
- [verified] Go commands named `huh` found on [pkg.go.dev](https://pkg.go.dev/search?q=huh&m=package):
  - [`github.com/mchudgins/go/cmd/huh`](https://pkg.go.dev/github.com/mchudgins/go/cmd/huh) (0 stars)
  - [`github.com/danielskowronski/helm-upgrade-helper/cmd/huh`](https://pkg.go.dev/github.com/danielskowronski/helm-upgrade-helper/cmd/huh)
    (0 stars)
  - [`github.com/goplus/huh`](https://pkg.go.dev/github.com/goplus/huh) (2 stars)

  All are negligible.
- [verified] The pkg.go.dev search for `how` returns "0 modules". [inference] `how` is a PostgreSQL English stopword,
  so pkg.go.dev search cannot find it. Go-installable `how` binaries found by other means:
  [connorgannaway/how](https://github.com/connorgannaway/how) and
  [patrykgruszka/how-cli](https://github.com/patrykgruszka/how-cli). A GitHub repo search ranked by stars for repos
  named `how` found nothing CLI-like above 2 stars. The exception is
  [poteto/how](https://github.com/poteto/how) (1,170 stars), an agent skill with no binary.

### Other registries (beyond the ticket, because `npm i -g`, `pipx`, and `cargo install` put binaries on PATH)

- [verified] [crates.io `huh`](https://crates.io/api/v1/crates/huh) v0.2.11 has binary `huh`, described as "A CLI tool
  that provides AI-powered analysis and suggestions". Its source is
  [surajssc1232/huh](https://github.com/surajssc1232/huh) (44 stars, Gemini API, "analysis … of your most recently
  executed command"). It is the closest functional twin of our `huh`. The repo contains a PKGBUILD, but no AUR package
  `huh` exists.
- [verified] [crates.io `how`](https://crates.io/api/v1/crates/how) v0.2.1 has binary `how`, described as "How was a
  command installed?" ([George-Miao/how](https://github.com/George-Miao/how), 2 stars).
- [verified] [PyPI `how`](https://pypi.org/pypi/how/json) v0.1.1 declares `console_scripts` `how=how:command_line_runner`
  ([setup.py](https://github.com/chenjiandongx/how/blob/master/setup.py)). It has 128 stars and about 119
  downloads/month ([pypistats](https://pypistats.org/api/packages/how/recent)).
- [verified] [npm `huh`](https://registry.npmjs.org/huh) v2.0.1 has `bin: { huh: "bin/huh" }` (BOFH excuses) and 298
  downloads/month ([npm downloads](https://api.npmjs.org/downloads/point/last-month/huh)).
  [npm `how`](https://registry.npmjs.org/how) is a library with no `bin`.

## Shells and frameworks

- [verified] Locally on macOS 27.2.1, with zsh 5.9 and bash 3.2.57:
  - `type how huh` reports "not found" in an interactive zsh with the user's rc files.
  - `zsh -f` reports `whence -w how huh` as `none`.
  - Neither name appears in zsh `${(k)builtins}` or `${(k)reswords}`, or in bash `compgen -b` or `compgen -k`.
  - Neither exists in `/bin`, `/usr/bin`, `/sbin`, `/usr/sbin`, or `/usr/libexec`.
- [inference] Bash 5.x adds no builtin with either name. See the
  [Bash builtins list](https://www.gnu.org/software/bash/manual/html_node/Bash-Builtins.html) and the
  [Bourne builtins list](https://www.gnu.org/software/bash/manual/html_node/Bourne-Shell-Builtins.html). Bash 5 itself
  was not run here.
- [verified] fish ([fish-shell](https://github.com/fish-shell/fish-shell) at `329cd69`) has no builtin source under
  `src/builtins`, no `doc_src/cmds` page, and no `share/functions` or completion file named `how*` or `huh*`. fish is not
  installed locally.
- [verified] [oh-my-zsh](https://github.com/ohmyzsh/ohmyzsh) at `267fbbc` and
  [prezto](https://github.com/sorin-ionescu/prezto) at `a7c6167` define no alias, function, or file named `how` or
  `huh`. A full-tree grep matches the words only in comments and help strings.

## Not checked

- Fedora, openSUSE, Alpine, MacPorts, Snap, and Flatpak. The ticket did not list them.
- Arch file lists (`pacman -F`).
- Private or unindexed Homebrew taps.
- The search.nixos.org JSON backend was not queried directly, so Nix "programs" coverage rests on the web UI and on
  source search.
