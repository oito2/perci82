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

package db

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strings"

	"github.com/oito2/perci82/internal/executor"
	"github.com/oito2/perci82/internal/i18n"
	"github.com/oito2/perci82/internal/ui"
)

// validDatabaseName is a database name that can be backtick-quoted and
// passed as an argument without escaping: letters, digits, '_', '$' and
// '-', not starting with '-', at most 64 characters.
var validDatabaseName = regexp.MustCompile(`^[A-Za-z0-9_$][A-Za-z0-9_$-]{0,63}$`)

// systemDatabases are MariaDB's own databases, left out of ListDatabases.
var systemDatabases = []string{"information_schema", "performance_schema", "mysql", "sys"}

// ValidateDatabaseName refuses a name validDatabaseName doesn't accept.
func ValidateDatabaseName(name string) error {
	if !validDatabaseName.MatchString(name) {
		return errors.New(i18n.Tr("db.badName", i18n.Args{"name": name}))
	}
	return nil
}

// ListDatabases returns the databases of the MariaDB container, sorted,
// without MariaDB's own ones.
func ListDatabases(ctx context.Context, exe *executor.Executor, container, user, pass string) ([]string, error) {
	var names []string
	err := withDBSession(ctx, exe, container, pass, func(envPath string) error {
		var out bytes.Buffer
		if err := exe.Run(ctx, executor.Options{Stdout: &out, Stderr: io.Discard},
			"docker", "exec", "--env-file", envPath, container,
			"mariadb", "-u", user, "-N", "-B", "-e", "SHOW DATABASES",
		); err != nil {
			return fmt.Errorf("list the databases: %w", err)
		}
		for _, line := range strings.Split(out.String(), "\n") {
			name := strings.TrimSpace(line)
			if name != "" && !slices.Contains(systemDatabases, name) {
				names = append(names, name)
			}
		}
		return nil
	})
	slices.Sort(names)
	return names, err
}

// CreateDatabase creates database in utf8mb4 (utf8mb4_unicode_ci) when it
// doesn't exist; an existing database is left as it is.
func CreateDatabase(ctx context.Context, exe *executor.Executor, stdout io.Writer, container, user, pass, database string) error {
	if err := ValidateDatabaseName(database); err != nil {
		return err
	}
	return withDBSession(ctx, exe, container, pass, func(envPath string) error {
		ui.Info(stdout, i18n.Tr("db.run.creatingDatabase", i18n.Args{"name": database}))
		if err := exe.Run(ctx, executor.Options{Stdout: stdout, Stderr: stdout},
			"docker", "exec", "--env-file", envPath, container,
			"mariadb", "-u", user, "-e",
			"CREATE DATABASE IF NOT EXISTS `"+database+"` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci",
		); err != nil {
			return fmt.Errorf("create the database %s: %w", database, err)
		}
		return nil
	})
}

// RestoreInto imports the SQL file srcFile into database, creating the
// database when it doesn't exist. An empty database restores the file as
// it is (Restore). A file that selects or creates databases itself (a
// dump of all databases) is refused, since it would write outside
// database; the client also runs with --one-database, which skips the
// statements run while another database is selected.
func RestoreInto(ctx context.Context, exe *executor.Executor, stdout io.Writer, container, user, pass, database, srcFile string) error {
	if database == "" {
		return Restore(ctx, exe, stdout, container, user, pass, srcFile)
	}
	if err := ValidateDatabaseName(database); err != nil {
		return err
	}
	multi, err := selectsDatabases(srcFile)
	if err != nil {
		return err
	}
	if multi {
		return errors.New(i18n.Tr("db.restoreMulti", nil))
	}
	return withDBSession(ctx, exe, container, pass, func(envPath string) error {
		ui.Info(stdout, i18n.Tr("db.run.restoringInto", i18n.Args{"name": database}))
		if err := exe.Run(ctx, executor.Options{Stdout: stdout, Stderr: stdout},
			"docker", "exec", "--env-file", envPath, container,
			"mariadb", "-u", user, "-e", "CREATE DATABASE IF NOT EXISTS `"+database+"`",
		); err != nil {
			return fmt.Errorf("create the database %s: %w", database, err)
		}
		f, err := os.Open(srcFile)
		if err != nil {
			return fmt.Errorf("open the backup file: %w", err)
		}
		defer func() { _ = f.Close() }()
		if err := exe.Run(ctx, executor.Options{Stdin: f, Stdout: stdout, Stderr: stdout},
			"docker", "exec", "-i", "--env-file", envPath, container,
			"mariadb", "-u", user, "--one-database", database,
		); err != nil {
			return fmt.Errorf("restore: %w", err)
		}
		ui.Success(stdout, i18n.Tr("db.run.restored", nil))
		return nil
	})
}

// selectsDatabases reports whether the SQL file has a statement that
// selects or creates a database at the start of a line (see
// selectsDatabase), as a dump of all databases has. Lines of any length
// are read without holding them in memory.
func selectsDatabases(path string) (bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return false, fmt.Errorf("open the backup file: %w", err)
	}
	defer func() { _ = f.Close() }()
	r := bufio.NewReaderSize(f, 64*1024)
	lineStart := true
	for {
		chunk, err := r.ReadSlice('\n')
		if lineStart && selectsDatabase(chunk) {
			return true, nil
		}
		lineStart = err == nil // a full buffer is the middle of a line
		switch {
		case err == nil, errors.Is(err, bufio.ErrBufferFull):
		case errors.Is(err, io.EOF):
			return false, nil
		default:
			return false, fmt.Errorf("read the backup file: %w", err)
		}
	}
}

// databaseStatements are the statement openings, uppercased with blanks
// collapsed to one space, that select or create a database: SQL
// statements and the mariadb client's own commands (use, connect, \u, \r).
var databaseStatements = [][]byte{
	[]byte("USE "), []byte("USE`"),
	[]byte("CREATE DATABASE"), []byte("CREATE SCHEMA"),
	[]byte("CREATE OR REPLACE DATABASE"), []byte("CREATE OR REPLACE SCHEMA"),
	[]byte("CONNECT "), []byte("CONNECT`"),
	[]byte(`\U `), []byte(`\R `),
}

// selectsDatabase reports whether line starts with one of
// databaseStatements, in any case, after leading blanks and /*...*/
// comments. The opening of an executable comment (/*!NNNNN, /*M!NNNNN) is
// skipped like a blank, since its content runs.
func selectsDatabase(line []byte) bool {
	rest := line
	for {
		rest = bytes.TrimLeft(rest, " \t\r\n")
		if !bytes.HasPrefix(rest, []byte("/*")) {
			break
		}
		if after, ok := executableCommentBody(rest); ok {
			rest = after
			continue
		}
		end := bytes.Index(rest[2:], []byte("*/"))
		if end < 0 {
			return false
		}
		rest = rest[2+end+2:]
	}
	head := rest[:min(len(rest), 64)]
	norm := make([]byte, 0, len(head)+1)
	for _, c := range bytes.ToUpper(head) {
		if c == ' ' || c == '\t' || c == '\r' || c == '\n' {
			if len(norm) > 0 && norm[len(norm)-1] == ' ' {
				continue
			}
			c = ' '
		}
		norm = append(norm, c)
	}
	for _, p := range databaseStatements {
		if bytes.HasPrefix(norm, p) {
			return true
		}
	}
	return false
}

// executableCommentBody returns what follows the opening of an executable
// comment (/*! or /*M! and an optional version number) at the start of s.
func executableCommentBody(s []byte) ([]byte, bool) {
	var rest []byte
	switch {
	case bytes.HasPrefix(s, []byte("/*!")):
		rest = s[3:]
	case bytes.HasPrefix(s, []byte("/*M!")):
		rest = s[4:]
	default:
		return nil, false
	}
	return bytes.TrimLeft(rest, "0123456789"), true
}
