🌐 [Português](../../pt-br/system/modeling.md) | **English** | 🏠 [Index](../index.md)

---

# 3D Modeling

Sets up 3D printing work: **Blender** to model, **CrealityPrint** to slice, and AI agents (Claude Code or the Gemini CLI) that model in Blender through MCP servers and skills. The screen has two tabs before **Run**:

- **Programs** — Blender and CrealityPrint.
- **AI agents** — the agents, the Blender MCP server, the AI-Toolkit MCP server and the skills.

Everything installs for your user only, in your home folder; only CrealityPrint's FUSE 2 library asks for your password.

![3D Modeling → Programs](../../img/system-modeling.png)

## Programs

Each program shows its installed version and **Install**, or **Update** and **Uninstall**, which asks first.

| Program | Where it comes from | Installed in |
|---|---|---|
| Blender | The latest stable release at [blender.org](https://www.blender.org/download/), checked against its published SHA-256 | `~/.local/share/perci82/blender`, command `blender`, menu entry |
| CrealityPrint | The latest stable AppImage of [CrealityPrint](https://github.com/CrealityOfficial/CrealityPrint/releases), checked against its SHA-256 | `~/.local/share/perci82/crealityprint`, command `crealityprint`, menu entry |

- Both install and update to the newest stable release as soon as it is published, without the 14-day wait Perci82 applies to other downloads; pre-releases are skipped.
- Blender comes with two official extensions turned on: **3D Print Toolbox** (mesh checks for printing) and **3MF format** (import and export of `.3mf`). Updating to a new Blender series copies your preferences and add-ons from the previous one when the new series has none yet.
- CrealityPrint needs the FUSE 2 library to run: `libfuse2t64` on Debian, Ubuntu and Mint, `fuse-libs` on Fedora. Installing adds it when it is missing.
- **Uninstall** removes the program, its command and its menu entry. Blender keeps `~/.config/blender`; CrealityPrint keeps its settings and the FUSE 2 library.

## AI agents

![3D Modeling → AI agents](../../img/system-modeling-agents.png)

### Agents

**Claude Code** (official installer) and the **Gemini CLI** (npm; Node.js comes first through nvm when it is missing) with **Install** and **Uninstall**. Claude Code updates itself. The MCP servers and skills below are set up in the agents that are installed, for your user (in every folder).

### Blender MCP

Lets the agent drive the open Blender: read the scene, create and change objects, run Python. Choose one and click **Apply**; only one can be active, because both use the same port:

| Option | What it is |
|---|---|
| **None** | Turns both add-ons off and removes the server from the agents. |
| **MCP for Blender (community)** | [mcp-for-blender](https://github.com/ahujasid/mcp-for-blender), for Blender 3.0 or newer. Perci installs its add-on in Blender and turns its telemetry off. |
| **Blender Lab MCP (official)** | The [Blender Foundation's MCP server](https://projects.blender.org/lab/blender_mcp), for Blender 5.1 or newer. Perci adds the **Blender Lab** extensions repository to Blender, installs the add-on from it and turns on Blender's **Allow Online Access** (**Edit → Preferences → System**), without which the add-on does not start. |

Applying installs the add-on, turns the other one off, and registers the server as `blender` in the agents. The servers run with [uv](https://docs.astral.sh/uv/), installed in `~/.local/bin` the first time. Open Blender before the agent: the add-on starts the server when Blender opens.

### AI-Toolkit MCP

**Enable** registers the [AI-Toolkit](https://github.com/sanchousf/ai-toolkit) CAD server as `ai-toolkit-cad` in the agents: CAD, boolean operations and print checks without Blender. **Disable** removes it.

### Skills

Each set has **Install** or **Remove**:

| Set | Skills |
|---|---|
| **oito2: 3D printing** | Perci's own skill `oito2-3d-printing`: a scene in millimetres, mesh cleanup, checks with the 3D Print Toolbox, FDM design rules, multi-colour 3MF and handing the file to CrealityPrint. It ships with Perci82. |
| **AI-Toolkit** | Seven skills from [sanchousf/ai-toolkit](https://github.com/sanchousf/ai-toolkit): CAD, mesh repair, slicer checks, visual inspection, macros, rigging and video. |
| **Pixel Print Kit** | [pixel-print-kit](https://github.com/barissinall/pixel-print-kit): pixel art and logos into keychains, magnets and multi-colour plates. |

- Perci's own skill goes to `~/.claude/skills` and `~/.gemini/skills`. The third-party sets come in their latest version through the [skills](https://www.npmjs.com/package/skills) CLI, into `~/.agents/skills` (read by the Gemini CLI) with links in `~/.claude/skills`.
- Third-party skills run Python scripts: the agent installs what they need and asks for your approval when it does.

CrealityPrint on Linux has no command-line mode for checking or slicing a file, so the skills do every check in Blender and then open the file in CrealityPrint (`crealityprint file.3mf`).
