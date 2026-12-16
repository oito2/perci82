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

package gui

import (
	"context"
	"io"

	"github.com/oito2/perci82/internal/appstack"
	"github.com/oito2/perci82/internal/i18n"
	"github.com/oito2/perci82/internal/system/cleanup"
)

// CleanupItem is one row of the Limpeza screen.
type CleanupItem struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Description string `json:"description"`
	SizeText    string `json:"sizeText"`
	Available   bool   `json:"available"`
}

// cleanupTexts maps each cleanup item to the message keys of its label and
// description.
var cleanupTexts = map[string][2]string{
	cleanup.PackageCache:  {"cleanup.item.package-cache", "cleanup.desc.package-cache"},
	cleanup.Journal:       {"cleanup.item.journal", "cleanup.desc.journal"},
	cleanup.FlatpakUnused: {"cleanup.item.flatpak-unused", "cleanup.desc.flatpak-unused"},
	cleanup.Thumbnails:    {"cleanup.item.thumbnails", "cleanup.desc.thumbnails"},
	cleanup.Trash:         {"cleanup.item.trash", "cleanup.desc.trash"},
}

// scanCleanup is replaced in tests.
var scanCleanup = cleanup.Scan

// GetCleanupItems measures what the Limpeza screen can clean, without
// changing anything.
func (l *LinuxService) GetCleanupItems() []CleanupItem {
	items := []CleanupItem{}
	for _, it := range scanCleanup(context.Background(), l.exe) {
		row := CleanupItem{
			ID:          it.ID,
			Label:       i18n.Tr(cleanupTexts[it.ID][0], nil),
			Description: i18n.Tr(cleanupTexts[it.ID][1], nil),
			Available:   it.Available,
		}
		switch {
		case !it.Available:
			row.SizeText = i18n.Tr("cleanup.unavailable", nil)
		case it.Size < 0:
			row.SizeText = i18n.Tr("cleanup.unknownSize", nil)
		default:
			row.SizeText = appstack.HumanSize(it.Size)
		}
		items = append(items, row)
	}
	return items
}

// RunCleanup cleans the items whose IDs are in ids (cleanup.Order). The
// cached check of pending updates is dropped afterwards.
func (l *LinuxService) RunCleanup(ids []string) error {
	return l.runAction(func(stdout io.Writer) error {
		defer forgetPending()
		return cleanup.Clean(context.Background(), l.exe, stdout, ids)
	})
}
