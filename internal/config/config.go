// Copyright (C) 2026  OITO2
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"

	"github.com/oito2/perci82/internal/fsutil"
)

const (
	configDir  = ".perci"
	configFile = "config.yaml"
)

// Config holds all user-configurable settings for perci.gnl.
type Config struct {
	WorkspacePath string       `yaml:"workspace_path"`
	FlatpakScope  string       `yaml:"flatpak_scope,omitempty"`
	Docker        DockerConfig `yaml:"docker,omitempty"`

	// GUITheme is Perci82 Dev's theme: "system" or an OITO2 preset ID
	// (see the theme package). Any other value — unset, or a daisyUI
	// theme saved by Perci 1.9 — reads as "system".
	GUITheme string `yaml:"gui_theme,omitempty"`

	// ProjectNotesPath is the folder holding one notes folder per project
	// with an AI context (PROJECT.md, notes/, plans/, references/), kept
	// outside the projects' repositories. Empty keeps the project rules in
	// each project's .instructions/PROJECT.md.
	ProjectNotesPath string `yaml:"project_notes_path,omitempty"`

	// LocalhostDisabled turns off <workspace>/localhost, the folder of the
	// Docker stack: no container can be created or imported while it is
	// set. False (the default) keeps it on.
	LocalhostDisabled bool `yaml:"localhost_disabled,omitempty"`

	// BackupsPath is the folder the database backups and the exports open
	// in by default. Empty turns it off.
	BackupsPath string `yaml:"backups_path,omitempty"`

	// SystemGUITheme is Perci82 System's theme, with the same values as
	// GUITheme.
	SystemGUITheme string `yaml:"system_gui_theme,omitempty"`

	// Language is Perci82 Dev's language: "system" or a locale ("pt-BR",
	// "en"; see the i18n package). Any other value, unset included, reads
	// as "system".
	Language string `yaml:"language,omitempty"`

	// SystemLanguage is Perci82 System's language, with the same values as
	// Language.
	SystemLanguage string `yaml:"system_language,omitempty"`

	// SidebarLogo and AppIcon are the mascot color variants ("blue"/"pink",
	// see SidebarLogos()/AppIcons()) earlier Perci versions saved for the
	// sidebar logo and the window icon. They are read only; Update never
	// changes them.
	SidebarLogo string `yaml:"sidebar_logo,omitempty"`
	AppIcon     string `yaml:"app_icon,omitempty"`

	// GitAccounts lists the registered Git hosting accounts, in menu order.
	GitAccounts []GitAccount `yaml:"git_accounts,omitempty"`

	// AgentSkills tracks the skills.sh skills installed through the GUI.
	// config.yaml is the source of truth for what is installed; nothing is
	// derived from the skills CLI output.
	AgentSkills []AgentSkillInstall `yaml:"agent_skills,omitempty"`

	// MCPServers tracks the MCP servers registered through the GUI.
	// config.yaml is the source of truth for what is registered.
	MCPServers []MCPServerInstall `yaml:"mcp_servers,omitempty"`

	// MCPBinaries records the MCP server binaries Perci installed into
	// ~/.local/bin, one per server, shared by every scope it is registered
	// in.
	MCPBinaries []MCPBinary `yaml:"mcp_binaries,omitempty"`

	// MoodlePlugins tracks the plugin development folders mounted into
	// Moodle containers through the GUI.
	MoodlePlugins []MoodlePluginMount `yaml:"moodle_plugins,omitempty"`

	// AIContexts lists the folders whose AI context was applied or
	// registered through the GUI, in registration order.
	AIContexts []AIContext `yaml:"ai_contexts,omitempty"`

	// AIContextCategories lists the categories a registered folder can be
	// filed under, in alphabetical order.
	AIContextCategories []string `yaml:"ai_context_categories,omitempty"`

	// AIContextGroups lists the notes groups, in alphabetical order.
	AIContextGroups []AIContextGroup `yaml:"ai_context_groups,omitempty"`

	// PostinstallApplied lists, per post-install profile ID, the IDs of the
	// post-install actions without a detectable system state that finished
	// successfully.
	PostinstallApplied map[string][]string `yaml:"postinstall_applied,omitempty"`

	// PostinstallMachineID is the /etc/machine-id PostinstallApplied was
	// recorded on; records from another machine ID (e.g. the OS was
	// reinstalled keeping $HOME) don't count as applied.
	PostinstallMachineID string `yaml:"postinstall_machine_id,omitempty"`

	// TrayEnabled turns on the system tray icon. Off by default; the zero
	// value is the default, so there is no OrDefault helper.
	TrayEnabled bool `yaml:"tray_enabled,omitempty"`

	// SystemTrayEnabled turns on Perci82 System's tray icon and its watch
	// for updates. Off by default.
	SystemTrayEnabled bool `yaml:"system_tray_enabled,omitempty"`
}

// MoodlePluginMount is one plugin development folder bind-mounted into a
// Moodle container's code: DevPath appears at RelPath inside the html
// folder of the app whose folder is App. App + RelPath identify the record.
type MoodlePluginMount struct {
	App       string `yaml:"app"`
	Component string `yaml:"component"` // e.g. "local_example"
	DevPath   string `yaml:"dev_path"`
	RelPath   string `yaml:"rel_path"` // e.g. "public/local/example"
	// MegaIgnore and MegaIgnoreRule are set when perci added MegaIgnoreRule
	// to the .megaignore file MegaIgnore for this mount; removing the mount
	// removes that line again.
	MegaIgnore     string `yaml:"mega_ignore,omitempty" json:"-"`
	MegaIgnoreRule string `yaml:"mega_ignore_rule,omitempty" json:"-"`
}

// AIContext is one folder with an AI context: Name is the unique label
// shown in the list, Path the folder (the record's key), Models and Agents
// the standards (catalog names) and agent IDs the context was applied
// with.
type AIContext struct {
	Name   string   `yaml:"name"`
	Path   string   `yaml:"path"`
	Models []string `yaml:"models,omitempty"`
	Agents []string `yaml:"agents,omitempty"`
	// Notes is the folder of the project's notes under project_notes_path:
	// the project folder's name, with a -2, -3... suffix when another
	// context already has that name. Empty until a notes folder is set.
	Notes string `yaml:"notes,omitempty"`
	// Category is one of Config.AIContextCategories, or empty.
	Category string `yaml:"category,omitempty"`
	// Group is the name of one of Config.AIContextGroups the project's
	// notes folder belongs to, or empty.
	Group string `yaml:"group,omitempty"`
}

// AIContextGroup is a notes folder shared by several projects: each member
// keeps its own notes folder inside Path, and its agents may write all of
// Path. Path is relative to project_notes_path; Instructions is added to
// the AGENTS.md of every member.
type AIContextGroup struct {
	Name         string `yaml:"name"`
	Path         string `yaml:"path"`
	Instructions string `yaml:"instructions,omitempty"`
}

// GitAccount is one registered Git hosting account: its identity and SSH
// key apply to every repository under Folder. ID is the stable key used in
// file names; Name is the label shown in the menu.
type GitAccount struct {
	ID       string `yaml:"id"`
	Name     string `yaml:"name"`
	Provider string `yaml:"provider"` // "github" or "gitlab"
	Host     string `yaml:"host"`
	// SSHPort is the SSH port of a self-hosted server; 0 means 22.
	SSHPort  int    `yaml:"ssh_port,omitempty"`
	Username string `yaml:"username"`
	GitName  string `yaml:"git_name"`
	GitEmail string `yaml:"git_email"`
	Folder   string `yaml:"folder"`
	SSHKey   string `yaml:"ssh_key"`
	// KeyGenerated is true when perci generated SSHKey for this account.
	KeyGenerated bool `yaml:"key_generated,omitempty"`
	// HasToken is true when an API token for this account is stored in
	// the system keyring; the token itself is never written here.
	HasToken bool `yaml:"has_token,omitempty"`
	// Pending lists repositories imported for this account and not
	// cloned yet.
	Pending []PendingRepo `yaml:"pending,omitempty"`
	// ContactEmail is the contact address written into the generated
	// community files of the account's repositories.
	ContactEmail string `yaml:"contact_email,omitempty"`
	// RepoSettings holds per-repository settings that override the
	// account's.
	RepoSettings []RepoSettings `yaml:"repo_settings,omitempty"`
}

// RepoSettings are the settings of one repository of an account, at Path
// (relative to the account folder, written with "/"; "." for the folder
// itself).
type RepoSettings struct {
	Path         string `yaml:"path"`
	ContactEmail string `yaml:"contact_email,omitempty"`
}

// PendingRepo is a repository waiting to be cloned into Path (relative
// to the account folder) from URL.
type PendingRepo struct {
	Path string `yaml:"path"`
	URL  string `yaml:"url"`
}

// AgentSkillInstall records one (skill, scope) pair. Global installs are
// one global set (Folder empty); Local installs are scoped per project
// folder — the same skill can be installed in some project folders and
// not others, so Folder is part of the key alongside Slug.
type AgentSkillInstall struct {
	Slug   string `yaml:"slug"`
	Global bool   `yaml:"global"`
	Folder string `yaml:"folder,omitempty"`
	// Agents lists the agents that accepted the skill; empty in records
	// written before it existed.
	Agents []string `yaml:"agents,omitempty"`
}

// MCPServerInstall records one (mcp server, scope) pair, with the same
// convention as AgentSkillInstall. Param is the extra value (a folder or a
// file path) some servers need at registration time, persisted so an
// update can re-register with the same value.
type MCPServerInstall struct {
	Slug   string `yaml:"slug"`
	Global bool   `yaml:"global"`
	Folder string `yaml:"folder,omitempty"`
	Param  string `yaml:"param,omitempty"`
	// Agents lists the agents that accepted the registration; empty in
	// records written before it existed.
	Agents []string `yaml:"agents,omitempty"`
}

// MCPBinary records one MCP server binary Perci installed: the catalog
// slug, the release tag and the SHA-256 of the installed file. A file at
// the binary's path counts as Perci's only while its SHA-256 matches.
type MCPBinary struct {
	Slug    string `yaml:"slug"`
	Version string `yaml:"version"`
	SHA256  string `yaml:"sha256"`
}

// firstMatchOrDefault returns value when it is one of allowed, def
// otherwise.
func firstMatchOrDefault(value string, allowed []string, def string) string {
	for _, v := range allowed {
		if value == v {
			return value
		}
	}
	return def
}

// SidebarLogos is the fixed set of mascot logo variants the GUI offers for
// its sidebar.
func SidebarLogos() []string {
	return []string{"blue", "pink"}
}

// DefaultSidebarLogo is used when SidebarLogo is unset or not one of
// SidebarLogos().
const DefaultSidebarLogo = "blue"

// SidebarLogoOrDefault returns cfg.SidebarLogo when it is one of
// SidebarLogos(), DefaultSidebarLogo otherwise.
func (c *Config) SidebarLogoOrDefault() string {
	return firstMatchOrDefault(c.SidebarLogo, SidebarLogos(), DefaultSidebarLogo)
}

// AppIcons is the fixed set of window/taskbar icon variants the GUI
// offers. The window icon is set at creation, so a saved value takes
// effect only the next time the app starts.
func AppIcons() []string {
	return []string{"blue", "pink"}
}

// DefaultAppIcon is used when AppIcon is unset or not one of AppIcons().
const DefaultAppIcon = "blue"

// AppIconOrDefault returns cfg.AppIcon when it is one of AppIcons(),
// DefaultAppIcon otherwise.
func (c *Config) AppIconOrDefault() string {
	return firstMatchOrDefault(c.AppIcon, AppIcons(), DefaultAppIcon)
}

// App type values for AppContainer.Type. "generic" behaves exactly like
// "php" in the appstack package; it differs only as a catalog label.
// AppTypeNode is a standalone Node/JS container that runs whatever
// DevCommand says, regardless of framework. AppTypePHPNode is a single
// multi-process container pairing a PHP api/ with a Node app/. Only these
// two types use the NodeVersion/DevCommand/DevPort fields.
const (
	AppTypeMoodle  = "moodle"
	AppTypePHP     = "php"
	AppTypeGeneric = "generic"
	AppTypeNode    = "node"
	AppTypePHPNode = "php_node"
)

// DockerConfig holds settings for the per-project "Container Aplicativo"
// Docker stack (internal/appstack).
type DockerConfig struct {
	NginxCreated bool `yaml:"nginx_created,omitempty"`
	// SeleniumCreated records that the shared Selenium container was created
	// through Perci82 Dev.
	SeleniumCreated bool `yaml:"selenium_created,omitempty"`
	// Services lists the shared service containers created through Perci82
	// Dev, by name ("mailpit", "redis", "adminer"; see
	// appstack.SharedServices).
	Services []string       `yaml:"services,omitempty"`
	MariaDB  MariaDBConfig  `yaml:"mariadb,omitempty"`
	Apps     []AppContainer `yaml:"apps,omitempty"`
}

// HasService reports whether the shared service name is registered in
// Services.
func (d DockerConfig) HasService(name string) bool {
	return slices.Contains(d.Services, name)
}

// MariaDBConfig holds the shared MariaDB container's credentials for the
// per-project Docker stack. Every AppContainer with DBAccess=true connects
// using these same credentials (network-only access, no per-project
// database or user).
//
// DataUser/DataPass record the credentials MariaDB's data directory was
// first initialized with. They (and DBRootPass) are kept after the
// container is removed from the stack, so re-creating it over the same
// data with credentials the database doesn't know is refused.
type MariaDBConfig struct {
	DBUser     string `yaml:"db_user,omitempty"`
	DBPass     string `yaml:"db_pass,omitempty"`
	DBRootPass string `yaml:"db_root_pass,omitempty"`
	DataUser   string `yaml:"data_user,omitempty"`
	DataPass   string `yaml:"data_pass,omitempty"`
}

// AppContainer describes one "Container Aplicativo": a single project's
// own container, folder, PHP version and *.localhost URL. config.yaml is
// the source of truth for the list of containers.
type AppContainer struct {
	Name       string `yaml:"name"`        // display label ("Nome do aplicativo")
	Folder     string `yaml:"folder"`      // folder name = container name (technical); validated by appstack.ValidAppFolder
	Type       string `yaml:"type"`        // AppTypeMoodle | AppTypePHP | AppTypeGeneric | AppTypeNode | AppTypePHPNode
	URL        string `yaml:"url"`         // "<label>.localhost"; validated by appstack.ValidAppURL
	PHPVersion string `yaml:"php_version"` // "7.4".."8.4"; unused (empty) by AppTypeNode
	DBAccess   bool   `yaml:"db_access"`

	// MoodleVersion is one of appstack.MoodleVersions() ("3.x", "4.1",
	// "4.2-4.3", "4.4-4.5", "5.0", "5.1+") or "4.x" for containers saved
	// before the 4.x split. Used only by AppTypeMoodle, empty for every other
	// type. It is persisted separately from PHPVersion because the PHP ranges
	// overlap while the Nginx routing recipes differ. Empty is treated as
	// "5.1+".
	MoodleVersion string `yaml:"moodle_version,omitempty"`

	// NodeVersion, DevCommand and DevPort are used only by AppTypeNode and
	// AppTypePHPNode — empty/zero for every other type, kept out of
	// config.yaml by omitempty.
	NodeVersion string `yaml:"node_version,omitempty"` // e.g. "22", "24", "26"; validated by appstack.ValidNodeVersion
	DevCommand  string `yaml:"dev_command,omitempty"`  // e.g. "npm run dev" — free text, run by supervisord (php_node) or as the container's own CMD (node)
	DevPort     int    `yaml:"dev_port,omitempty"`     // e.g. 5173 — the dev server's port, proxy_pass'd by Nginx; validated by appstack.ValidDevPort

	// PHPMemoryLimit overrides the PHP memory_limit of the shared image
	// (appstack.DefaultPHPMemoryLimit, "512M") for this app. It is written to
	// a per-app php.ini snippet bind-mounted into the container's
	// /usr/local/etc/php/conf.d/, so it survives container recreation. Empty
	// means use the image default. Used by every PHP-family type; unused
	// (empty) by AppTypeNode. Validated by appstack.ValidPHPMemoryLimit.
	PHPMemoryLimit string `yaml:"php_memory_limit,omitempty"`

	// XdebugMode is the xdebug.mode of this app ("debug", "develop,debug"
	// or "coverage"); empty means off. It is written to the same per-app
	// php.ini snippet as PHPMemoryLimit. Unused (empty) by AppTypeNode.
	// Validated by appstack.ValidXdebugMode.
	XdebugMode string `yaml:"xdebug_mode,omitempty"`

	// WorkerCommand is an optional extra background process (a queue/job
	// consumer) that runs alongside php-fpm and the Node dev server inside an
	// AppTypePHPNode container, managed by supervisord. Empty means no extra
	// process. Used only by AppTypePHPNode. Free text like DevCommand: never
	// regex-validated, passed only through the container's environment/shell,
	// never interpolated into a host-side command.
	WorkerCommand string `yaml:"worker_command,omitempty"`

	// DisabledTools lists the tools of the app's command (appstack.AppTools:
	// "composer", "phpunit", "phpcs", "moodle-cs") turned off in its
	// checklist; every other tool the app's type offers is on, so an app
	// saved before the checklist existed has them all.
	DisabledTools []string `yaml:"disabled_tools,omitempty"`

	// Behat turns on the app's Behat test site: an HTTP-only Nginx server
	// for "<folder>-behat.test" with the app's own root, reachable from the
	// stack's containers through a network alias of the Nginx container.
	// Used only by AppTypeMoodle; false for every other type.
	Behat bool `yaml:"behat,omitempty"`
	// Cron runs a Moodle app's cron every minute, through a timer of the
	// user's systemd instance (AppTypeMoodle only).
	Cron bool `yaml:"cron,omitempty"`
}

// Load reads ~/.perci/config.yaml and returns its content — an empty
// Config, without error, when the file doesn't exist yet. No field is
// defaulted here (see Workspace).
func Load() (*Config, error) {
	path, err := configPath()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return &Config{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	return &cfg, nil
}

// mu serializes Update calls within this process and guards currentApp;
// config.lock serializes them with the other Perci82 application.
var mu sync.Mutex

// Update loads the config, applies mutate to it, and writes back only the
// top-level keys mutate changed. Use it for any read-modify-write of the
// config.
//
// It holds config.lock for the whole cycle, so the file is re-read after
// any other process's write and no update is lost. Every key mutate did
// not change keeps its bytes in the file — keys this version doesn't know
// included — and a changed key the running application doesn't own (see
// SetApp) fails with a *ForeignKeyError before anything is written.
// When nothing changed, the file is not written.
//
// The merge works on top-level keys only: a changed key is written whole,
// from this version's Config, so sub-keys under it that this version does
// not know (written by a newer version, e.g. new fields under docker) are
// dropped.
//
// The file holds credentials (the MariaDB root/user passwords), so it is
// 0600 and ~/.perci is kept 0700. The data is synced to disk before the
// rename, so a power loss cannot leave an empty config.yaml. A config.yaml
// that is a symlink (as dotfile managers make it) stays one: its target is
// written (fsutil.WriteThroughLink).
func Update(mutate func(cfg *Config) error) error {
	mu.Lock()
	defer mu.Unlock()

	unlock, err := lockConfig()
	if err != nil {
		return err
	}
	defer unlock()

	path, err := configPath()
	if err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("read config: %w", err)
	}

	var before, cfg Config
	if err := yaml.Unmarshal(data, &before); err != nil {
		return fmt.Errorf("parse config: %w", err)
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return fmt.Errorf("parse config: %w", err)
	}
	if err := mutate(&cfg); err != nil {
		return err
	}

	merged, changed, err := mergeChanged(data, &before, &cfg)
	if err != nil {
		return err
	}
	if len(changed) == 0 {
		return nil
	}
	if err := checkOwnership(currentApp, changed); err != nil {
		return err
	}
	if err := fsutil.WriteThroughLink(path, merged, 0o600); err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	return nil
}

// FlatpakFlag returns the --system or --user scope flag based on the config.
// Falls back to --system when the config cannot be loaded or the scope is unset.
func FlatpakFlag() string {
	cfg, err := Load()
	if err != nil {
		// Config unreadable (corrupt file, permission denied, ...): falls
		// back to --system, same as an unset scope.
		return "--system"
	}
	if cfg.FlatpakScope == "user" {
		return "--user"
	}
	return "--system"
}

// ExpandPath resolves a leading ~ or ~/ against the user's home directory.
func ExpandPath(path string) (string, error) {
	if path != "~" && !strings.HasPrefix(path, "~/") {
		return path, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("get home dir: %w", err)
	}
	if path == "~" {
		return home, nil
	}
	return filepath.Join(home, path[2:]), nil
}

func configPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("get home dir: %w", err)
	}
	return filepath.Join(home, configDir, configFile), nil
}

// StackInUse reports whether anything of the Docker stack is registered:
// a container (Nginx, MariaDB, Selenium, a shared service or an app) or a
// Development Folder. Their mounts and units hold absolute paths under the
// workspace.
func (c *Config) StackInUse() bool {
	d := c.Docker
	return d.NginxCreated || d.SeleniumCreated || d.MariaDB.DBUser != "" ||
		len(d.Services) > 0 || len(d.Apps) > 0 || len(c.MoodlePlugins) > 0
}

// Workspace is the workspace folder: WorkspacePath, or ~/workspace when
// it isn't set. Load never fills WorkspacePath in, so everything that
// needs the actual folder resolves it here.
func (c *Config) Workspace() (string, error) {
	if c.WorkspacePath != "" {
		return c.WorkspacePath, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("get home dir: %w", err)
	}
	return filepath.Join(home, "workspace"), nil
}
