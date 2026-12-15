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

package appstack

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/oito2/perci82/internal/dev/nettimeout"
	"github.com/oito2/perci82/internal/executor"
	"github.com/oito2/perci82/internal/i18n"
	"github.com/oito2/perci82/internal/ui"
)

// SupportedPHPVersions is the full list of PHP versions a Container
// Aplicativo can be created with.
var SupportedPHPVersions = []string{"7.4", "8.0", "8.1", "8.2", "8.3", "8.4"}

// ValidPHPVersion reports whether v is one of SupportedPHPVersions.
func ValidPHPVersion(v string) bool {
	for _, s := range SupportedPHPVersions {
		if s == v {
			return true
		}
	}
	return false
}

func phpTag(version string) string { return strings.ReplaceAll(version, ".", "") }

// Moodle version range identifiers: the release-series buckets the
// "Versão do Moodle" question (Container Aplicativo, AppTypeMoodle only)
// offers. Each one fixes both which PHP versions are valid
// (PHPVersionsForMoodleVersion) and which Nginx routing recipe applies
// (buildAppServerBlock):
//   - 3.x and every 4.x bucket serve straight from the project root via
//     index.php, no r.php, no /public split.
//   - 5.0 uses r.php as the front controller but has no /public split
//     (root stays at the project folder).
//   - 5.1+ additionally serves all web-accessible files from /public.
//
// 3.x and the 4.x buckets share one Nginx recipe (appMoodleClassicRouting)
// but keep separate identifiers because their PHP ranges differ.
// MoodleVersion4x is the former single 4.x bucket: still accepted (with the
// 4.1 PHP range) for containers already saved with it, but no longer offered.
// 5.0 and 5.1+ overlap in PHP (8.3/8.4) and differ in Nginx recipe (r.php-only
// vs the /public split), so MoodleVersion is its own persisted
// config.AppContainer field instead of being inferred from PHPVersion.
const (
	MoodleVersion3x     = "3.x"
	MoodleVersion41     = "4.1"
	MoodleVersion42to43 = "4.2-4.3"
	MoodleVersion44to45 = "4.4-4.5"
	MoodleVersion4x     = "4.x"
	MoodleVersion50     = "5.0"
	MoodleVersion51Plus = "5.1+"
)

// moodleVersionPHP maps each Moodle version range to the PHP versions valid
// for every release in it. MoodleVersion51Plus covers 5.1, 5.2 and 5.3, so
// it offers only PHP 8.3/8.4: 5.2 and 5.3 require PHP 8.3 or later.
var moodleVersionPHP = map[string][]string{
	MoodleVersion3x:     {"7.4"},
	MoodleVersion41:     {"7.4", "8.0", "8.1"},
	MoodleVersion42to43: {"8.0", "8.1", "8.2"},
	MoodleVersion44to45: {"8.1", "8.2", "8.3"},
	MoodleVersion4x:     {"7.4", "8.0", "8.1"},
	MoodleVersion50:     {"8.2", "8.3", "8.4"},
	MoodleVersion51Plus: {"8.3", "8.4"},
}

// MoodleVersions returns the Moodle version range identifiers offered for
// new containers, in the order the "Versão do Moodle" select lists them.
// MoodleVersion4x is not included.
func MoodleVersions() []string {
	return []string{MoodleVersion3x, MoodleVersion41, MoodleVersion42to43, MoodleVersion44to45, MoodleVersion50, MoodleVersion51Plus}
}

// ValidMoodleVersion reports whether v is one of MoodleVersions() or
// MoodleVersion4x.
func ValidMoodleVersion(v string) bool {
	_, ok := moodleVersionPHP[v]
	return ok
}

// PHPVersionsForMoodleVersion returns the PHP versions valid for the given
// Moodle version range, or nil if moodleVersion isn't one of MoodleVersions().
func PHPVersionsForMoodleVersion(moodleVersion string) []string {
	return moodleVersionPHP[moodleVersion]
}

// ValidPHPVersionForMoodleVersion reports whether version is one of the PHP
// versions valid for moodleVersion.
func ValidPHPVersionForMoodleVersion(moodleVersion, version string) bool {
	for _, v := range moodleVersionPHP[moodleVersion] {
		if v == version {
			return true
		}
	}
	return false
}

// ImageName returns the perci-managed base image tag for a PHP version,
// e.g. "perci-php81" for "8.1" — built once per version and reused by every
// Container Aplicativo on that version.
func ImageName(version string) string { return "perci-php" + phpTag(version) }

// Versions pinned in the PHP images, so a rebuild never picks up whatever is
// newest upstream: redis (supports PHP 7.4 to 8.4), xdebug (3.1.x is the last
// line supporting PHP 7.4, 3.4.x supports 8.0 to 8.4) and the composer
// image, fixed by tag and by the digest of its multi-platform index.
const (
	redisVersion        = "6.3.0"
	xdebugVersion       = "3.4.7"
	xdebugVersionPHP74  = "3.1.6"
	composerImage       = "2.11.3@sha256:7300b1d7254fa3d1db0d6b30f006f7898fc768f28db6720607cb66e59566032f"
	downloadCurlOptions = nettimeout.CurlShellFlags
)

// phpunitSelect is the shell snippet of the PHP images that sets VER and
// HASH to the newest PHPUnit release (and its phar's SHA-256) that runs on
// the image's full PHP_VERSION: 9.6 needs PHP 7.3, 10.5 needs 8.1, 11.5
// needs 8.2 and 12.5 needs 8.3.
const phpunitSelect = `case "$PHP_VERSION" in \
      7.*|8.0.*) VER=9.6.39; HASH=4c744cafd21b1a1f85f2a05e764fadba001a7e0758e2369fff71748988aa2187;; \
      8.1.*) VER=10.5.67; HASH=0635a0a340df88ea3a2c4e726a0df14160fbb542550a36cbda70921dbd756f95;; \
      8.2.*|8.3.*) VER=11.5.58; HASH=9d488cd5e62b8eea20dd50ea1e2b65ff6e3837183922f152c7264407f82c368e;; \
      *) VER=12.5.45; HASH=2223380a477aef6b2ad4dc87d587710bbb608d53f027f2b0210e35cf246c6e72;; \
    esac;`

// phpDockerfileBody is the Dockerfile every perci-php<version> image builds
// from, without the leading PHP_VERSION build-arg declaration, so the combo
// Dockerfile can declare its arguments ahead of an extra first stage.
// Building the image bakes in the invoking user's UID (ARG UID / usermod
// www-data), so every Container Aplicativo on this version shares one image
// without a permission mismatch on the bind-mounted html folder. Images
// based on Debian bullseye (PHP 7.4 and 8.0), which is out of support, take
// their packages from archive.debian.org.
const phpDockerfileBody = `FROM php:${PHP_VERSION}-fpm

ARG UID=1000

RUN . /etc/os-release; if [ "$VERSION_CODENAME" = bullseye ]; then \
      sed -i -e 's#deb.debian.org/debian-security#archive.debian.org/debian-security#' \
             -e 's#deb.debian.org/debian#archive.debian.org/debian#' /etc/apt/sources.list; \
    fi

RUN apt-get update && apt-get install -y --no-install-recommends \
    curl locales \
    libzip-dev libpng-dev libicu-dev libxml2-dev libonig-dev \
    libjpeg-dev libfreetype6-dev libpq-dev libcurl4-openssl-dev libxslt-dev \
 && rm -rf /var/lib/apt/lists/*

# Generates the en_AU.UTF-8 locale that Moodle's PHPUnit requires and the
# pt_BR.UTF-8 locale of Moodle's pt_br language pack.
RUN printf 'en_AU.UTF-8 UTF-8\npt_BR.UTF-8 UTF-8\n' >> /etc/locale.gen && locale-gen

RUN docker-php-ext-configure gd --with-freetype --with-jpeg

RUN docker-php-ext-install \
    pdo_mysql mysqli intl zip gd soap mbstring exif xml opcache

RUN if pecl install redis-` + redisVersion + `; then docker-php-ext-enable redis; else echo "WARN: redis extension not installed" >&2; fi
RUN case "$PHP_VERSION" in 7.4.*) XDEBUG=` + xdebugVersionPHP74 + `;; *) XDEBUG=` + xdebugVersion + `;; esac; \
    if pecl install "xdebug-${XDEBUG}"; then docker-php-ext-enable xdebug; else echo "WARN: xdebug extension not installed" >&2; fi

COPY --from=composer:` + composerImage + ` /usr/bin/composer /usr/bin/composer

RUN set -e; \
    cd /tmp; \
    PHPCS_VERSION=3.13.6; \
    curl ` + downloadCurlOptions + ` -fsSL "https://github.com/PHPCSStandards/PHP_CodeSniffer/releases/download/${PHPCS_VERSION}/phpcs.phar" -o phpcs.phar; \
    echo "aed4148cee26285a73e694a98d4675b84f81ef86b2581f811d3c402c0d3d7d23  phpcs.phar" | sha256sum -c -; \
    curl ` + downloadCurlOptions + ` -fsSL "https://github.com/PHPCSStandards/PHP_CodeSniffer/releases/download/${PHPCS_VERSION}/phpcbf.phar" -o phpcbf.phar; \
    echo "1ae3e93556cabb88b56f59b1facf3a607b8a2bef5ecc9002be8774deb021a791  phpcbf.phar" | sha256sum -c -; \
    mv phpcs.phar /usr/local/bin/phpcs; \
    mv phpcbf.phar /usr/local/bin/phpcbf; \
    chmod +x /usr/local/bin/phpcs /usr/local/bin/phpcbf

RUN set -e; \
    cd /tmp; \
    ` + phpunitSelect + ` \
    curl ` + downloadCurlOptions + ` -fsSL "https://phar.phpunit.de/phpunit-${VER}.phar" -o phpunit.phar; \
    echo "${HASH}  phpunit.phar" | sha256sum -c -; \
    mv phpunit.phar /usr/local/bin/phpunit; \
    chmod +x /usr/local/bin/phpunit

# The Moodle coding standard and the standards it builds on, at fixed
# versions checked by SHA-256. phpcs knows them only when the app's command
# passes --runtime-set installed_paths (moodle-cs on in the app's
# checklist).
RUN set -e; \
    cd /tmp; \
    fetch() { \
        curl ` + downloadCurlOptions + ` -fsSL "$1" -o standard.tar.gz; \
        echo "$2  standard.tar.gz" | sha256sum -c -; \
        mkdir -p "/opt/phpcs-standards/$3"; \
        tar -xzf standard.tar.gz -C "/opt/phpcs-standards/$3" --strip-components=1 --no-same-owner; \
        rm standard.tar.gz; \
    }; \
    fetch "https://github.com/moodlehq/moodle-cs/archive/refs/tags/v3.9.2.tar.gz" 5580b2de025a0b5019d3f6ef9149f280ea251848f2fc79352992deb84603a758 moodle-cs; \
    fetch "https://github.com/PHPCSStandards/PHPCSExtra/archive/refs/tags/1.5.1.tar.gz" ee20b0d5f1f295dba7f37b259283c6c7544b57803600c9b825d10806ad614c1c PHPCSExtra; \
    fetch "https://github.com/PHPCSStandards/PHPCSUtils/archive/refs/tags/1.2.3.tar.gz" 1bd2198fefb8e9081ce35332127aca50f01cd4106d6f7f6bd28c0d507041d6c9 PHPCSUtils; \
    chmod -R a+rX /opt/phpcs-standards

RUN usermod -u ${UID} www-data
WORKDIR /var/www/html
`

// DefaultPHPMemoryLimit is the memory_limit baked into phpIni below: what
// every Container Aplicativo gets unless its own config.AppContainer.
// PHPMemoryLimit overrides it via a per-app bind-mounted conf.d snippet
// (see WritePHPOverrides).
const DefaultPHPMemoryLimit = "512M"

// phpIni is the php.ini every perci-php<version> image bakes in.
const phpIni = `log_errors = On
error_log = /var/log/php/error.log

memory_limit = ` + DefaultPHPMemoryLimit + `
max_execution_time = 300
upload_max_filesize = 256M
post_max_size = 256M
max_input_vars = 5000

realpath_cache_size = 4096K
realpath_cache_ttl = 600

opcache.enable = 1
opcache.memory_consumption = 256
opcache.interned_strings_buffer = 16
opcache.max_accelerated_files = 20000
opcache.revalidate_freq = 2
opcache.validate_timestamps = 1
opcache.save_comments = 1
opcache.enable_cli = 1

display_errors = On
display_startup_errors = On
error_reporting = E_ALL

date.timezone = America/Sao_Paulo
expose_php = Off
cgi.fix_pathinfo = 1
zend.exception_ignore_args = On

file_uploads = On
max_file_uploads = 20

session.cookie_httponly = 1
session.use_strict_mode = 1
session.gc_maxlifetime = 1440

xdebug.mode = off
xdebug.client_host = host.docker.internal
xdebug.client_port = 9003
xdebug.start_with_request = yes
xdebug.log = /var/log/php/xdebug.log
`

// phpImageBody is phpDockerfileBody plus one extra COPY that bakes phpIni
// into the image at build time. phpIni is written into the build context as
// a sibling file; see EnsureImage.
const phpImageBody = phpDockerfileBody + "\nCOPY php.ini /usr/local/etc/php/php.ini\n"

// phpImageDockerfile is the complete Dockerfile of a perci-php<version>
// image.
const phpImageDockerfile = "ARG PHP_VERSION=8.1\n" + phpImageBody

// EnsureImage builds ImageName(version) from phpImageDockerfile, with phpIni
// baked in, when it's missing or was built from different content (see ensureImage). The build bakes in the invoking
// user's UID, so every Container Aplicativo on this version shares one
// image without a permission mismatch on the bind-mounted html folder.
func EnsureImage(ctx context.Context, exe *executor.Executor, stdout io.Writer, version string) error {
	if !ValidPHPVersion(version) {
		return errors.New(i18n.Tr("docker.badPHPVersion", i18n.Args{"version": version}))
	}
	return ensureImage(ctx, exe, stdout, phpImageBuild(version))
}

// phpImageBuild describes the ImageName(version) image.
func phpImageBuild(version string) imageBuild {
	return imageBuild{
		name:  ImageName(version),
		first: i18n.Tr("docker.firstPHP", i18n.Args{"version": version}),
		files: map[string]string{"Dockerfile": phpImageDockerfile, "php.ini": phpIni},
		args:  []string{"PHP_VERSION=" + version, fmt.Sprintf("UID=%d", os.Getuid())},
		bases: []string{"php:" + version + "-fpm"},
	}
}

// buildImage runs `docker build` for b in a temporary build context,
// labelling the image with b.hash(). The upstream base images are the ones
// already in the local image store (pulled on first use).
func buildImage(ctx context.Context, exe *executor.Executor, stdout io.Writer, b imageBuild) error {
	buildDir, err := os.MkdirTemp("", "perci-appstack-image-*")
	if err != nil {
		return fmt.Errorf("create the temporary build folder: %w", err)
	}
	defer func() { _ = os.RemoveAll(buildDir) }()
	for n, content := range b.files {
		if err := os.WriteFile(filepath.Join(buildDir, n), []byte(content), 0o644); err != nil {
			return fmt.Errorf("write %s: %w", n, err)
		}
	}

	args := []string{"build", "-t", b.name, "--label", imageLabel + "=" + b.hash()}
	for _, a := range b.args {
		args = append(args, "--build-arg", a)
	}
	args = append(args, "--", buildDir)
	if err := exe.Run(ctx, executor.Options{Stdout: stdout, Stderr: stdout}, "docker", args...); err != nil {
		return fmt.Errorf("build image %s: %w", b.name, err)
	}
	return nil
}

// imageLabel holds the hash of what an image was built from.
const imageLabel = "perci.hash"

// imageBuild is one perci-managed base image: its build-context files
// (name → content) and --build-arg values.
type imageBuild struct {
	name  string
	first string // why a first build happens, for the progress message
	files map[string]string
	args  []string
	bases []string // upstream images it is built FROM, refreshed by an image update
}

// hash identifies b's content: its files, in name order, and build args.
func (b imageBuild) hash() string {
	names := make([]string, 0, len(b.files))
	for n := range b.files {
		names = append(names, n)
	}
	sort.Strings(names)
	h := sha256.New()
	for _, n := range names {
		_, _ = fmt.Fprintf(h, "%s\x00%d\x00%s", n, len(b.files[n]), b.files[n])
	}
	for _, a := range b.args {
		_, _ = fmt.Fprintf(h, "arg\x00%s\x00", a)
	}
	return hex.EncodeToString(h.Sum(nil))[:16]
}

// ensureImage builds b when the image is missing or its perci.hash label
// differs from b.hash(): an image with no label or built from another
// Dockerfile/php.ini/supervisord.conf is rebuilt. Existing containers keep
// the image they were created from: the rebuild names the ones that need
// "Recriar".
func ensureImage(ctx context.Context, exe *executor.Executor, stdout io.Writer, b imageBuild) error {
	want := b.hash()
	got, inspectErr := exe.Output(ctx, executor.Options{}, "docker", "image", "inspect",
		"-f", `{{index .Config.Labels "`+imageLabel+`"}}`, "--", b.name)
	if inspectErr == nil && strings.TrimSpace(got) == want {
		return nil
	}
	rebuild := inspectErr == nil
	var users string
	if rebuild {
		users, _ = exe.Output(ctx, executor.Options{}, "docker", "ps", "-a",
			"--filter", "ancestor="+b.name, "--format", "{{.Names}}")
	}

	if rebuild {
		ui.Warning(stdout, i18n.Tr("docker.run.imageOutdated", i18n.Args{"image": b.name}))
	} else {
		ui.Info(stdout, i18n.Tr("docker.run.imageBuild", i18n.Args{"image": b.name, "reason": b.first}))
	}
	if err := buildImage(ctx, exe, stdout, b); err != nil {
		return err
	}
	if names := strings.Fields(users); len(names) > 0 {
		ui.Warning(stdout, i18n.Tr("docker.run.oldImage", i18n.Args{"names": strings.Join(names, ", ")}))
	}
	return nil
}

// PHPConfDir returns ~/.perci/appstack/php-conf/<folder>, where perci
// writes an app's per-container php.ini override (see
// WritePHPOverrides). It lives under ~/.perci rather than inside
// cfg.WorkspacePath.
func PHPConfDir(folder string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("get home folder: %w", err)
	}
	return filepath.Join(home, ".perci", "appstack", "php-conf", folder), nil
}

// phpMemoryLimitOverrideFile is the fixed filename perci writes inside
// PHPConfDir(folder). The "zz-" prefix makes it sort (and load, and
// therefore win) after the extension .ini files that docker-php-ext-enable
// drops into the same conf.d directory at build time.
const phpMemoryLimitOverrideFile = "zz-perci-overrides.ini"

// WritePHPOverrides (re)writes folder's php.ini override with
// memoryLimit (DefaultPHPMemoryLimit if empty) and xdebugMode ("off" if
// empty) and returns its path, meant to be bind-mounted read-only into
// /usr/local/etc/php/conf.d/ inside the app's own container
// (appRunArgs/comboAppRunArgs). It is never part of the shared image or
// the container's writable layer, so it takes effect per-app and survives
// Recriar/Editar. The file is rewritten in place, so a running container
// sees the new content after a restart.
func WritePHPOverrides(folder, memoryLimit, xdebugMode string) (string, error) {
	// Both values are validated here too, since they are interpolated
	// verbatim into an .ini file loaded by php-fpm inside the container.
	if memoryLimit != "" && !ValidPHPMemoryLimit.MatchString(memoryLimit) {
		return "", errors.New(i18n.Tr("docker.badMemoryLimit", i18n.Args{"value": memoryLimit}))
	}
	if !ValidXdebugMode(xdebugMode) {
		return "", errors.New(i18n.Tr("docker.badXdebugMode", i18n.Args{"value": xdebugMode}))
	}

	dir, err := PHPConfDir(folder)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("create %s: %w", dir, err)
	}
	if memoryLimit == "" {
		memoryLimit = DefaultPHPMemoryLimit
	}
	path := filepath.Join(dir, phpMemoryLimitOverrideFile)
	if xdebugMode == "" {
		xdebugMode = "off"
	}
	content := "memory_limit = " + memoryLimit + "\nxdebug.mode = " + xdebugMode + "\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return "", fmt.Errorf("write %s: %w", path, err)
	}
	return path, nil
}
