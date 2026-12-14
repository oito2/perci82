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
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/oito2/perci82/internal/executor"
	"github.com/oito2/perci82/internal/i18n"
	"github.com/oito2/perci82/internal/ui"
)

// Backup dumps all databases from the MariaDB container to the dest file path.
// The dump goes to a temporary file next to dest and replaces it only when
// it completes, so a failed dump leaves an existing dest untouched.
func Backup(ctx context.Context, exe *executor.Executor, stdout io.Writer, container, user, pass, dest string) error {
	return dump(ctx, exe, stdout, container, user, pass, dest, "--all-databases")
}

// BackupDatabase dumps the single database to dest, like Backup. The dump
// has no CREATE DATABASE nor USE statement, so it can be restored into any
// database (RestoreInto).
func BackupDatabase(ctx context.Context, exe *executor.Executor, stdout io.Writer, container, user, pass, database, dest string) error {
	if err := ValidateDatabaseName(database); err != nil {
		return err
	}
	return dump(ctx, exe, stdout, container, user, pass, dest, database)
}

// dump runs mariadb-dump in container with target (the databases to dump)
// and saves its output in dest through a temporary file.
func dump(ctx context.Context, exe *executor.Executor, stdout io.Writer, container, user, pass, dest string, target ...string) error {
	return withDBSession(ctx, exe, container, pass, func(envPath string) error {
		ui.Info(stdout, i18n.Tr("db.run.dumping", i18n.Args{"path": dest}))

		tmp, err := os.CreateTemp(filepath.Dir(dest), ".perci-backup-*.sql")
		if err != nil {
			return fmt.Errorf("create the backup file: %w", err)
		}
		defer func() { _ = os.Remove(tmp.Name()) }() // no-op once renamed
		if err := tmp.Chmod(0o600); err != nil {
			_ = tmp.Close()
			return fmt.Errorf("protect the backup file: %w", err)
		}

		// A consistent InnoDB snapshot without locking the tables,
		// including stored routines and events (skipped by default).
		args := []string{"exec", "--env-file", envPath, container,
			"mariadb-dump", "-u", user,
			"--single-transaction", "--skip-lock-tables", "--routines", "--events"}
		if err := exe.Run(ctx,
			executor.Options{Stdout: tmp, Stderr: stdout},
			"docker", append(args, target...)...,
		); err != nil {
			_ = tmp.Close()
			return fmt.Errorf("dump: %w", err)
		}
		if err := tmp.Sync(); err != nil {
			_ = tmp.Close()
			return fmt.Errorf("write the backup file: %w", err)
		}
		if err := tmp.Close(); err != nil {
			return fmt.Errorf("close the backup file: %w", err)
		}
		if err := os.Rename(tmp.Name(), dest); err != nil {
			return fmt.Errorf("save the backup in %s: %w", dest, err)
		}

		ui.Success(stdout, i18n.Tr("db.run.backedUp", i18n.Args{"path": dest}))
		return nil
	})
}
