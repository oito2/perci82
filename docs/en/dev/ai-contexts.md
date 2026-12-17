🌐 [Português](../../pt-br/dev/ai-contexts.md) | **English** | 🏠 [Index](../index.md)

---

# AI Contexts

An AI context is the set of rule files Perci82 Dev writes into a project folder for coding agents: the shared rules in `AGENTS.md`, one standard per technology under `.instructions/`, and each agent's own files. The side list has five screens: **Manage Categories**, **Manage Groups**, **Manage Projects**, **Manage Contexts** and **Export/Import**.

![AI Contexts → Manage Categories](../../img/dev-ai-contexts.png)

## What a context writes

| File | Written for | Holds |
|---|---|---|
| `AGENTS.md` | Every agent | The shared rules, the list of active standards (each with the tasks it covers) and a closing comment naming the agents |
| `.instructions/<STANDARD>.md` | Every agent | One file per checked standard |
| `.instructions/CUSTOM-<ID>.md` | Every agent | One file per checked [custom context](#custom-contexts-1) |
| `.instructions/PROJECT.md` | Every agent | The project's own rules; created once and never rewritten (see [Project notes](#project-notes)) |
| `CLAUDE.md` | Claude Code | Imports `AGENTS.md` and `.instructions/PROJECT.md` |
| `.claude/rules/perci/*.md` | Claude Code | The standards that cover file types, loaded only when Claude Code works on a matching file, and the custom contexts, loaded in every session |
| `.claude/settings.json` | Claude Code | Read rules that keep secrets and dependency folders out of reach, plus the [agent grants](#agent-grants) and [command rules](#command-rules) |
| `GEMINI.md` | Gemini | Imports `AGENTS.md` and `.instructions/PROJECT.md` |
| `.aiexclude` / `.geminiignore` | Gemini | Files kept out of Gemini Code Assist and Gemini CLI (`.geminiignore` leaves out `.gemini/`, so Gemini CLI can read its own settings) |
| `.gemini/settings.json` | Gemini | The agent grants and command rules |
| `.codex/config.toml` / `.codex/rules/perci.rules` | ChatGPT CLI (Codex) | The agent grants and command rules |
| `opencode.json` | OpenCode | An `instructions` entry that loads the project rules, plus the agent grants and command rules |

Codex and Antigravity read `AGENTS.md` as it is. The kept-out files are credentials (`.env`, `*.pem`, `*.key`, `config.php`, `wp-config.php`, `auth.json`…), dependency and data folders (`node_modules/`, `moodledata/`, `.git/`…), IDE folders and test/profiling output; `build/`, `out/`, `env/` and `.next/` stay readable when git tracks files in them; when git can't list its files (for example, it takes longer than 10 seconds), they stay out and the run log says so. `dist/` is always readable. A project whose context was applied by an earlier version still keeps `dist/` out until you use **Update** on it.

When **Apply**, **Update**, **Update all** or **Import** replaces existing files, its confirmation offers **Keep a .perci-bak copy of the replaced files** (unchecked each time): checked, each replaced file that differs keeps a copy with the `.perci-bak` suffix; unchecked, it is replaced without a copy. The agents' settings files Perci82 Dev only merges its keys into (`.claude/settings.json`, `.gemini/settings.json`, `opencode.json`): they may hold tokens, so they get no copy and keep their permissions. A `CLAUDE.md` or `GEMINI.md` that is a link to `AGENTS.md` is kept. Perci82 Dev does not change `opencode.jsonc`; it tells you which entry to add by hand.

## Manage Categories

Categories organize the projects: each project may have one category. They are only a way to organize the projects and change nothing in their files. Type a name (up to 40 characters, unique, case ignored) and click **Add**; each category shows how many projects use it. **Rename** also renames it in those projects. **Delete** asks first, telling how many projects will be left without a category; no project file changes. Categories are saved as `ai_context_categories` in `~/.perci/config.yaml`, and each folder's as `category` in `ai_contexts`.

## Manage Groups

Groups organize projects that share, at some level, the context and the notes folder. A group is a folder inside the [project notes folder](#project-notes), such as `<project notes folder>/edu/moodle` for the Moodle sites that develop the same plugins, or `<project notes folder>/edu/learnerflow` for an app and its plugin. Each project of the group keeps its own notes folder (with its `PROJECT.md`) inside the group folder, and the group folder holds the notes of the work they share, in subfolders the agents choose:

- The agents of each project may read and write the whole group folder (see [Agent grants](#agent-grants)).
- `AGENTS.md` describes the group: before a task, the agent analyses the group folder to understand the whole project the group covers. Before working on a shared subject, it reads the group's `INDEX.md` and uses the subfolder it names; when it names none, the agent works out which one applies or creates one, asks you when in doubt, and records the decision in `INDEX.md`. Perci creates `INDEX.md` once and never changes it.
- The group's **instructions**, when set, go into the `AGENTS.md` of every project of the group, for example "the notes of each plugin under development live in `plgn-<component>`".

The screen needs the project notes folder of **Settings**. The table lists each group with its **DevNotes base** (the group folder) and how many projects it has:

- **New group** asks for a name (up to 80 characters, unique, case ignored), the folder (a full path inside the project notes folder; **Choose** picks it) and the instructions (up to 4000 characters). The group folder can't be the project notes folder itself, overlap another group's folder or a project folder, or lie inside a project's notes folder.
- **Edit** changes them; the folder of a group with projects is locked. Renaming the group or changing its instructions leaves its projects **outdated**: use **Update** in **Applied contexts**.
- **Delete** works only for a group without projects; its folder and notes stay where they are.

Projects join a group in [Manage Projects](#manage-projects). Groups are saved as `ai_context_groups` in `~/.perci/config.yaml` (folders relative to the project notes folder), and each project's as `group` in `ai_contexts`.

## Manage Projects

The screen has two tabs: **Apply context** sets up one folder, and [Applied contexts](#applied-contexts) lists every registered folder.

1. Click **Choose folder** under **Choose the project folder** and pick the project folder (**Change folder** picks another one).
2. Optionally pick a **Category** (**No category** by default) and a **Group** (**None** by default; see [Manage Groups](#manage-groups)). **Group** needs [project notes](#project-notes) on.
3. Enter a **Name**: up to 80 characters, unique among the registered folders (case is ignored).
   - With project notes on, **Notes folder** shows the project's notes folder; type another full path or pick one with **Choose**. With a group, it starts on `<group folder>/<project folder name>`, and any folder inside the group folder may be chosen instead, as long as it is not another project's.
4. Check the **AI agents** the contexts are created for: at least one. The list stays disabled until a folder is chosen.
5. Choose a **Project type** or check the standards one by one, plus any [custom contexts](#custom-contexts).
6. Click **Apply**. A confirmation lists each file that will be created, updated or removed and, when existing files are replaced, offers a `.perci-bak` copy of them.

Applying writes the files of the checked agents and standards, removes the files Perci wrote for unchecked ones (only while they are still unedited), and registers the folder in **Applied contexts**. When no file changes, only the record is updated.

A registered project may join a group, leave it or change groups: pick the new **Group** (the notes folder follows it) and click **Apply**. As with any change of notes folder, the confirmation tells whether the current notes folder will be moved (the new one is missing or empty) or kept where it is (the new one already holds files). A project whose notes folder already is the chosen folder (for example, one set up by hand before the group existed) joins without moving anything.

### AI agents

| Agent | ID in `config.yaml` |
|---|---|
| Claude Code | `claude` |
| Gemini (CLI + Code Assist) | `gemini` |
| Antigravity | `antigravity` |
| ChatGPT CLI (Codex) | `codex` |
| OpenCode | `opencode` |

### Project types

A project type checks a set of standards at once; the checkboxes stay editable, and changing one sets the type back to **Custom**. For a folder with no standard yet, the type its files point to is chosen automatically ("Suggested by the folder's files.").

| Project type | Standards checked | Suggested when |
|---|---|---|
| MCP server in Go | Go, Go: MCP server, Project documentation, Documentation: MCP server | `go.mod` requires `github.com/modelcontextprotocol/go-sdk` |
| Go + Wails app | Go, Go: Wails v3, Project documentation, Documentation: Desktop app | `go.mod` requires `github.com/wailsapp/wails/v3` |
| Moodle plugin | Moodle, PHP Perci82, MySQL/MariaDB, Project documentation, Documentation: Moodle plugin | `version.php` sets `$plugin->component` |
| Rust + Tauri v2 app | Rust, Rust + Tauri v2, Project documentation, Documentation: Desktop app | The folder has `src-tauri/` |
| Rust tool (CLI or library) | Rust, Project documentation | The folder has `Cargo.toml` |
| Dart tool (CLI or package) | Dart, Project documentation | The folder has a `pubspec.yaml` without Flutter |
| Website | Website, Project documentation, Documentation: Web app | — |
| PHP + Slim system | PHP + Slim 4, PHP Perci82, MySQL/MariaDB, Project documentation, Documentation: Web app | `composer.json` requires `slim/slim` |
| Godot game (Android) | Godot 4 (GDScript), Project documentation, Documentation: Game | The folder has `project.godot` |

Rust + Tauri v2 app, Website and PHP + Slim system show a hint of what to add by hand: the frontend complement, Landing Page Design, or the data layer complement.

### Standards

A complement is listed under its base standard; checking it checks the base too, and Apply adds a missing base by itself.

| Standard | File | Covers |
|---|---|---|
| Linux Bash | `BASH.md` | Bash/shell scripts, command-line tools and installers |
| Go | `GO.md` | Go code: layout, errors, concurrency, tests, lint and releases |
| Go: MCP server | `GO-MCP.md` | MCP server with the official Go SDK (complements Go) |
| Go: Wails v3 | `WAILS.md` | Desktop app with Wails v3 (complements Go) |
| Rust | `RUST.md` | Rust code: Cargo, layout, errors, unsafe, tests, lints, dependencies and releases |
| Rust + Tauri v2 | `TAURI.md` | Rust + Tauri v2 app: commands, permissions, CSP, build and updater (complements Rust) |
| Tauri: Vanilla TS + Vite | `TAURI-VANILLA.md` | Plain TypeScript frontend with Vite (complements Tauri) |
| Tauri: SvelteKit | `TAURI-SVELTEKIT.md` | SvelteKit frontend, static (complements Tauri) |
| Tauri: React + Vite | `TAURI-REACT.md` | React + TypeScript frontend with Vite (complements Tauri) |
| PHP + Slim 4 | `PHP-SLIM.md` | PHP systems with Slim 4: layout, routes, middleware, DI, security and tests |
| Slim: PDO | `SLIM-PDO.md` | Data access with PDO (complements Slim) |
| Slim: Doctrine DBAL | `SLIM-DBAL.md` | Data access with Doctrine DBAL (complements Slim) |
| Slim: Eloquent | `SLIM-ELOQUENT.md` | Data access with Eloquent (complements Slim) |
| Moodle | `MOODLE.md` | Moodle plugins: file layout, APIs and architecture |
| PHP Perci82 | `PHP-PERCI82.md` | Running PHP, its tools, tests and the database in the project's Docker container (see [below](#php-perci82)) |
| Dart | `DART.md` | Dart code: SDK, layout, language, errors, async, tests, analysis and publishing |
| Dart + Flutter | `FLUTTER.md` | Flutter apps: architecture, widgets, state, tests and publishing (complements Dart) |
| Godot 4 (GDScript) | `GODOT.md` | Godot 4 games with GDScript, published on Android |
| MySQL/MariaDB | `MYSQL-MARIADB.md` | Schema, migrations, query tuning and configuration |
| TypeScript/Node | `TYPESCRIPT-NODE.md` | TypeScript and Node.js backends, CLIs and libraries |
| Docker/Compose | `DOCKER.md` | Dockerfiles and Compose: images, build, security and running |
| CI (GitHub Actions) | `GITHUB-ACTIONS.md` | Workflows: triggers, permissions, security, cache and releases |
| Website | `WEBSITE.md` | Websites: structure, accessibility, performance, SEO and hosting |
| Landing Page Design | `LANDING-PAGE.md` | Landing page design and building |
| Project documentation | `PROJECT-DOCUMENTATION.md` | README, docs/, CONTRIBUTING, license, GitHub files and releases |
| Documentation: MCP server | `PROJECT-DOCUMENTATION-MCP.md` | Documentation of an MCP server (complements Project documentation) |
| Documentation: Moodle plugin | `PROJECT-DOCUMENTATION-MOODLE.md` | Documentation of a Moodle plugin |
| Documentation: Desktop app | `PROJECT-DOCUMENTATION-DESKTOP.md` | Documentation of a desktop app |
| Documentation: Mobile app | `PROJECT-DOCUMENTATION-MOBILE.md` | Documentation of a mobile app |
| Documentation: Web app | `PROJECT-DOCUMENTATION-WEB.md` | Documentation of a web app |
| Documentation: Game | `PROJECT-DOCUMENTATION-GAME.md` | Documentation of a game |

`MOODLE.md` takes the Moodle version from the folder's `version.php` (or `public/version.php`); without one it says "unknown".

Each standard already in the folder shows a badge:

| Badge | Meaning |
|---|---|
| **applied** | The same as what this version of Perci82 Dev generates |
| **outdated** | Generated by an earlier version of Perci: Apply updates it |
| **edited** | Edited by hand: Apply replaces it, with a `.perci-bak` copy if you ask for one |

### Custom contexts

When you have [custom contexts](#custom-contexts-1), a **Custom Contexts** section lists them below the standards. They are checked like any standard; a project type does not change them.

### Registering an existing context

A folder whose files already hold a context generated by Perci, but that is not in **Applied contexts**, shows **Context not registered** with the standards and agents found. Enter the name, optionally pick the category, and click **Register**: the folder joins the list and no file changes.

### Applied contexts

The table lists every registered folder with **Name**, **Folder**, **Group** and **State**. **Filter** shows all of them, the ones with **No category** or the ones of one category; **Group** shows all of them, the ones without a group (**None**) or the ones of one group.

| State | Meaning |
|---|---|
| **up to date** | The files are what this version of Perci82 Dev generates for the registered context |
| **outdated** | Generated by an earlier version of Perci, or with files missing |
| **edited** | `AGENTS.md` has rules written by hand, or a registered standard was edited |
| **pending** | The folder doesn't exist on this machine; once it is created (for example, by cloning the repository), it shows as outdated |

A **different selection** badge means the folder's files hold other standards or agents than the registered ones.

| Action | What it does |
|---|---|
| **Update** | Regenerates the registered standards and agents, after a confirmation listing the changes; edited files are replaced, with a `.perci-bak` copy if you ask for one |
| **Update all** | The same for every outdated or edited folder the filters show; a missing folder is skipped |
| **Change** | Opens the folder in the **Apply context** tab with its registered category, group, name, agents and standards |
| **+** | Shows the folder's category, and its standards and agents as badges |
| **Remove** | Removes the Perci files still unedited and drops the folder from the list; edited files and `.instructions/PROJECT.md` stay. A missing folder is only dropped from the list |

**Update** and **Change** are off for a pending folder.

## Manage Contexts

### Perci82 contexts

Lists the standards Perci82 Dev ships, with what each one covers. **View** opens the text of a standard as Perci82 Dev writes it (placeholders such as the Moodle version are filled in only when it is applied). These contexts can't be edited.

### Custom contexts

Contexts with your own rules. **Add new context** opens a form with:

| Field | What it is |
|---|---|
| **Name** | Up to 80 characters, unique among your custom contexts (case is ignored) |
| **When to use** | Optional, up to 300 characters: the sentence `AGENTS.md` lists the context with, so agents know before which tasks to read it. Without it, the line says `Custom context "<name>"` |
| **Content** | The rules, in Markdown, up to 256 KiB |

Each custom context has **View**, **Edit** and **Delete**. They are saved in `~/.perci/user-contexts/`, one `<id>.md` file each (the ID comes from the first name and never changes, so renaming a context keeps it in the projects that use it). Uninstalling Perci82 Dev keeps this folder.

In a project, a custom context is written to `.instructions/CUSTOM-<ID>.md`. For Claude Code it also becomes a rule in `.claude/rules/perci/` with no file filter, so it loads in every session. The file's first line carries a SHA-256 signature of the rest:

- After you **Edit** a context, the projects that use it show as **outdated**; **Update** in **Applied contexts** writes the new text.
- A copy changed by hand in the project fails the signature and shows as **edited**.
- **Delete** is refused while a registered folder uses the context; the message names those folders. Uncheck the context in them, or remove them from **Applied contexts**, first.

## Export/Import

The screen has two tabs, **Export** and **Import**.

**Export** lists each folder with its name, path, and its applied agents and contexts as badges. It saves the checked folders, with their names, categories, standards and agents, to a YAML file (`perci-contextos-ia.yaml` by default) readable only by you; `.yaml` is added when the name you type has no `.yaml` or `.yml` extension. The file also carries the text of the custom contexts those folders use, the [notes folder](#project-notes) of each project that doesn't use the default one, relative to the project notes folder, and the [project groups](#manage-groups) of the projects, with their folders and instructions. Perci82 Dev 1.5 can't read a file that carries project groups. A folder inside the workspace (`workspace_path`, or `~/workspace` when it is not set) is saved with its path relative to the workspace; any other keeps its absolute path.

**Import** reads such a file (**Choose file**) and lists each folder:

| Label | Meaning |
|---|---|
| **gets the context** | The folder exists here: its context is generated and it is registered |
| **pending: the folder doesn't exist** | It is registered as pending in **Applied contexts** |
| **already registered here** | Kept as it is |
| **unavailable** | It can't be imported; the reason is shown |

Relative paths go into this machine's workspace. Each folder gets a name on this machine (**Name on this machine**), unique here and in the import, and **Change folder** picks another folder for it. Standards and agents this version doesn't know are left out and listed. Each folder also shows the project group and notes folder it gets here: the file's ones, inside this machine's project notes folder, or the default ones when the file's are taken here (the list says so). A project group of the file this machine doesn't have is created; one with the same name and another folder here leaves the project out of any group. Custom contexts the file carries are created here when the imported folders use them; one that already exists here (same ID) is kept as it is, with a warning when its text differs from the file's. A folder of the file that is your home folder, a folder above it or a hidden folder of it (such as `~/.claude`), a folder outside both your home folder and the workspace, or a relative folder that a link leads out of the workspace, is unavailable until you choose it with **Change folder**. The file must be the one the tab listed: when it changed since you chose it, the import is refused and you choose it again.

## Project notes

With **Settings → Project notes** set (saved as `project_notes_path`; see [Settings](settings.md)), each project gets a notes folder outside its repository, `<project notes folder>/<project folder name>/` by default. When another registered project already uses that name (two projects in different places with the same folder name), or its notes folder holds it or lies inside it, the new one gets `<project folder name>-2`, `-3`… The folder is saved in the context's record (`notes` in `ai_contexts`, relative to the project notes folder), so it never changes by itself:

```text
<project notes folder>/<project>/
├── PROJECT.md      # the project's rules, in place of .instructions/PROJECT.md
├── notes/          # notes and analyses
├── plans/          # implementation plans
└── references/     # reference material
```

**Notes folder**, in **Apply context**, chooses another folder for a project: a full path at any depth inside the project notes folder, such as `<project notes folder>/clients/<project>`. It may not exist yet: **Apply** creates it. It can't be the project notes folder itself, the notes folder of another project (nor hold it or lie inside it), or be, hold or lie inside a registered project's folder. When a project that already has notes gets another folder, **Apply** moves the current folder there if the new one doesn't exist or is empty; when it already holds files, nothing is moved: the project uses the new folder and the old one stays where it is (the confirmation and the log say so). **Details** (the **+** of **Applied contexts**) shows each project's notes folder.

The folder is created on **Apply** or **Update**. `AGENTS.md` gets a "Project Notes" section, and `CLAUDE.md`, `GEMINI.md` and `opencode.json` load the notes `PROJECT.md`. The project's rules move there:

- Rules in `.instructions/PROJECT.md` join the notes `PROJECT.md` (under a "Moved from …" heading when the notes file already exists), and the old file is renamed `.instructions/PROJECT.md.perci-bak`; an untouched template is deleted instead.
- Rules written by hand in `AGENTS.md` move too.

Without the setting, nothing changes: each project keeps its rules in `.instructions/PROJECT.md`, and hand-written rules found in `AGENTS.md` move there. After changing the notes folder, use **Update** in **Applied contexts**.

## Agent grants

A context lets each checked agent reach the project notes folder, or the folder of its [project group](#manage-groups) (read and write), and run the [PHP Perci82](#php-perci82) app command without asking. Each grant goes into the agent's per-project settings:

| Agent | File | Notes folder | App command |
|---|---|---|---|
| Claude Code | `.claude/settings.json` | `permissions.additionalDirectories` and an `Edit(…)` rule | `Bash(<app> *)` in `permissions.allow` |
| Gemini | `.gemini/settings.json` | `context.includeDirectories` | `run_shell_command(<app>)` in `tools.allowed` |
| ChatGPT CLI (Codex) | `.codex/config.toml`, `.codex/rules/perci.rules` | `writable_roots` of `[sandbox_workspace_write]` | A `prefix_rule` with `decision="allow"` |
| OpenCode | `opencode.json` | `external_directory` and `edit` permissions | A `shell` permission |

Antigravity has no per-project setting for this. Entries you wrote yourself stay; in `opencode.json`, Perci's permissions go at the start of the list, since OpenCode applies the last rule that matches: a `deny` or `ask` of yours after them still wins; Perci's entries that no longer apply are taken out. A settings file that isn't valid JSON is left as it is, with a warning. The `.codex/` files are Perci's own: one without its `# Generated by Perci82 Dev` first line is not changed.

## Command rules

`AGENTS.md` lets the agents read this repository and any other used as a reference, compare it with its remote, download references and follow pushes, workflow runs and releases — but never change the local history or publish. Each checked agent also gets these limits in its per-project settings:

| Commands | Rule |
|---|---|
| Read-only Git (`git status`, `diff`, `log`, `show`, `blame`, `ls-remote`, `rev-parse`…), `git fetch`, `git clone`; read-only `gh` (`gh run list/view/watch`, `gh release list/view/download`, `gh pr list/view/checks/diff`, `gh issue list/view`, `gh repo view`, `gh workflow list/view`, `gh attestation verify`, `gh api`) | Run without asking |
| `git branch`, `git tag`, `git config`; `git … push` written another way; `gh api` with another method, fields or a body, and `gh api graphql` | Ask first |
| `git add`, `commit`, `stash`, `checkout`, `switch`, `restore`, `merge`, `pull`, `rebase`, `reset`, `clean`… and `git push`; `gh` commands that create, edit, delete, merge, comment, upload, run or cancel (`gh release create`, `gh pr merge`, `gh workflow run`, `gh secret`…) | Never run |

| Agent | Where | Notes |
|---|---|---|
| Claude Code | `permissions.allow`, `ask` and `deny` of `.claude/settings.json` | A deny rule wins over an allow, yours included |
| Gemini | `tools.allowed` and `tools.exclude` of `.gemini/settings.json` | No per-project ask rule, and no `gh api`: Gemini asks for them as for any other command |
| ChatGPT CLI (Codex) | `prefix_rule` lines in `.codex/rules/perci.rules` (`allow`, `prompt`, `forbidden`) | Loaded only for a trusted project; no `gh api` |
| OpenCode | `shell` permissions in `opencode.json` | Also asks before editing `opencode.json`, `opencode.jsonc` and `.opencode/` |

Antigravity has no per-project setting: it follows `AGENTS.md` only. The rules match how a command starts, so they are not a security boundary — `AGENTS.md` tells the agents never to work around them.

`AGENTS.md` also lets an agent adjust its own settings, the project's and the user's, only after you approve the change. Claude Code and Codex already ask before editing their own settings.

## PHP Perci82

The **PHP Perci82** standard (in the Moodle plugin and PHP + Slim system types) writes `.instructions/PHP-PERCI82.md` from the settings of the [Docker](docker.md) app that holds the project, as its project root or as a mounted development folder (Node apps don't count). It describes:

- The app: type, versions, URL and the host and container folders.
- The app's command (for example `loja composer install`) and its enabled tools: Composer, PHPUnit, PHP_CodeSniffer, npm in PHP + Node apps, and the `moodle` standard and CLI scripts in Moodle apps.
- In Moodle apps, the tests: how to initialize and run PHPUnit and, when the app's [Behat test site](docker.md#behat) is on, the Behat site's address, the `config.php` lines it needs and the commands that initialize it and run the scenarios. Without the Selenium container the commands leave `@javascript` scenarios out; with Behat off, the file tells the agent to ask you to turn it on.
- The database: host, port, database and user, when the app has database access. The password is never written: the file says it is only in the app's environment (`DB_PASS`).
- The mounted development folders, logs and restarts.

The file's first line carries a SHA-256 signature of the rest. A signed copy written for earlier app settings (including turning the Behat test site on or off and creating or removing the Selenium container) shows as **outdated**, and **Update** rewrites it; a copy changed by hand fails the signature and shows as **edited**. When no Docker app holds the folder, the standard is skipped (the confirmation shows "not generated (no Docker app uses this folder)").
