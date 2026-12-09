**In short:** AI coding agents (Claude Code, Codex, Cursor, Copilot) can't see how your PHP project runs on *your*
machine, so they guess, and on Windows they often guess wrong. Write it down for them: an `AGENTS.md` file in the
project, which most agents read, plus a `CLAUDE.md` that imports it for Claude Code. Keep machine-specific details
(paths, ports) in a git-ignored file it points to. kiln writes and updates that file for every site with one switch.

> **Disclosure:** I make kiln, which the last section uses. The rest works with any setup.

## What goes wrong without it

Ask an agent to "run the migrations" or "fix the failing test" in a PHP project on Windows, and you'll see:

- **The wrong PHP.** The agent runs `php`, which is whatever comes first on `PATH`: maybe XAMPP's PHP 8.0, maybe a
  PHP with no `php.ini`, so `pdo_mysql` and `mbstring` aren't loaded and Composer refuses to install.
- **A second server.** It runs `php artisan serve` or `php -S localhost:8000` for a site that nginx is already
  serving at `https://shop.test`, then tests the wrong one.
- **Invented database settings.** It guesses `DB_PASSWORD=` or `root/root`, or "fixes" `.env` to match.
- **Edits in the wrong place.** It changes the generated nginx config or `php.ini` copy instead of the source, and
  the change disappears on the next restart.
- **Lost time on HTTPS.** It calls `https://shop.test` from PHP or Node, which don't trust your local certificate
  authority, and spends ten minutes on SSL errors.

None of this is the agent being bad. It simply has no way to know your setup.

## AGENTS.md: one file most agents read

[AGENTS.md](https://agents.md/) is an open format, described as "a README for agents": a markdown file at the root
of a repository with the instructions a coding agent needs. Codex, Cursor, GitHub Copilot's coding agent, Gemini
CLI, Jules, Junie, Windsurf, Zed, Aider and many others read it. Claude Code reads `CLAUDE.md`, and a `CLAUDE.md`
can pull in another file with an `@` import, so one line keeps both in sync:

```markdown
@AGENTS.md
```

## What to put in it

Write what a new developer would need on day one, and what an agent can't discover by reading code. For a PHP
project on Windows:

```markdown
# AGENTS.md

## Running this project
- The site is served by nginx at https://shop.test. Don't start another server
  (php artisan serve, php -S).
- Use PHP 8.3 for everything in this repo. Machine-specific paths are in
  .local/setup.md (not in git); read it before running php or composer.

## Commands
- Install: composer install
- Tests: php artisan test
- Code style: vendor/bin/pint

## Database
- MySQL on 127.0.0.1:3306, database "shop". The password is in .env; never
  print it or commit it.

## Don't touch
- Generated config under C:\kiln\etc\ (edit the source settings instead).

## HTTP calls from code
- PHP and Node don't trust the local HTTPS certificate. Call http://shop.test
  from code and tests.
```

Then keep the machine-specific part out of git, because it differs per developer:

```markdown
# .local/setup.md (git-ignored)
$env:Path  = "C:\php\8.3;" + $env:Path
$env:PHPRC = "C:\php\8.3"
php -v   # must say 8.3
```

Three rules make it work well:

1. **Be specific and runnable.** "Use PHP 8.3" is less useful than the exact lines that put PHP 8.3 first.
2. **Never write secrets.** Point to where the password lives (`.env`, a command) instead of copying it.
3. **Keep it current.** A guide that says PHP 8.2 after you moved to 8.4 is worse than none. That's the hard part
   when you maintain it by hand.

## The automatic way: kiln's AI guide

kiln knows every site's real setup, so it can write and maintain this for you. Flip the **AI guide** switch on a
site (or run `kiln guide add`) and:

- **`.kiln/ai-guide.md`** gets this machine's details: the site's URL, the exact PHP build and how to run it and
  Composer with the right `php.ini`, extensions that didn't load, the database `.env` points at and whether its
  driver is loaded, the log files, kiln commands, and what not to touch. The folder ignores itself in git.
- **`AGENTS.md`** gets a short pointer to that file, and **`CLAUDE.md`** imports `AGENTS.md` for Claude Code.
  Both are safe to commit. kiln only edits between its `<!-- kiln:begin -->` markers, so your own text in those
  files stays as it is, and turning the guide off removes exactly what it added.
- **It stays current.** kiln rewrites the guide on every start and reload, so it follows PHP version, port and
  path changes. Change the site's PHP from 8.2 to 8.4 and the agent sees 8.4 the next time it reads the file.
- **No passwords.** The guide says to run `kiln db creds` instead.

A shortened example of what an agent reads:

```markdown
## Site
- URL: https://shop.test
- The site is already being served by nginx. Don't start another server
  (php -S, artisan serve).

## PHP 8.3
$env:Path  = "C:\kiln\bin\php\8.3.36;" + $env:Path
$env:PHPRC = "C:\kiln\etc\php\8.3"
php -v; composer install

## Database (MySQL 8.4)
- Host 127.0.0.1, port 3306, user root
- Password: run `kiln db creds`
```

## Frequently asked questions

### What is AGENTS.md?

An open, plain-markdown file at the root of a repository that tells AI coding agents how to work on the project:
how to run it, test it and what to avoid. It's read by Codex, Cursor, GitHub Copilot's coding agent, Gemini CLI,
Windsurf, Zed and many other tools.

### Does Claude Code read AGENTS.md?

Claude Code reads CLAUDE.md; putting the line @AGENTS.md in CLAUDE.md imports AGENTS.md, so both files stay in
sync whichever one a tool reads. kiln's AI guide sets this up automatically.

### Should I commit AGENTS.md to git?

Yes, the shared instructions belong in the repository. Keep machine-specific details such as local paths and
ports in a separate git-ignored file that AGENTS.md points to, and never put passwords in either.

### Why does my AI agent use the wrong PHP version on Windows?

Agents run commands in a terminal, so they use the first php.exe on PATH, which is often a different install than
the one serving your site. Tell the agent the exact commands in AGENTS.md, or use kiln, where php in any terminal
follows the site you're in.

### How do I stop an AI agent from running php artisan serve?

Say so in AGENTS.md: the site is already served at its address, don't start another server. kiln's AI guide
includes this line for every site it covers.
