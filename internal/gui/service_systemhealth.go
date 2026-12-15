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
	"strconv"
	"strings"
	"time"

	"github.com/oito2/perci82/internal/appstack"
	"github.com/oito2/perci82/internal/i18n"
	"github.com/oito2/perci82/internal/system/diagnose"
	"github.com/oito2/perci82/internal/system/health"
)

// HealthDisk is one file system of the "Saúde" section of Visão Geral.
type HealthDisk struct {
	Path string `json:"path"`
	Text string `json:"text"`
	Low  bool   `json:"low"`
}

// HealthInfo is the "Saúde" section of Visão Geral: disks, memory, swap,
// uptime and whether a restart is pending, as display texts.
type HealthInfo struct {
	Disks        []HealthDisk `json:"disks"`
	Memory       string       `json:"memory"`
	Swap         string       `json:"swap"`
	Uptime       string       `json:"uptime"`
	Reboot       bool         `json:"reboot"`
	RebootDetail string       `json:"rebootDetail,omitempty"`
}

// readHealth returns the state of the machine; replaced in tests.
var readHealth = health.Read

// GetHealth reads the state of the machine without changing anything.
func (h *SystemHomeService) GetHealth() HealthInfo {
	return healthInfo(readHealth(context.Background(), h.exe))
}

// healthInfo turns a health.Report into its display texts.
func healthInfo(r health.Report) HealthInfo {
	info := HealthInfo{Uptime: uptimeText(r.Uptime), Reboot: r.Reboot}
	for _, d := range r.Disks {
		info.Disks = append(info.Disks, HealthDisk{
			Path: d.Path,
			Low:  d.Low(),
			Text: i18n.Tr("health.disk", i18n.Args{
				"free": sizeText(d.Free), "total": sizeText(d.Total), "percent": strconv.Itoa(d.FreePercent()),
			}),
		})
	}
	if r.Memory.Total > 0 {
		info.Memory = i18n.Tr("health.memory", i18n.Args{"available": sizeText(r.Memory.Available), "total": sizeText(r.Memory.Total)})
	}
	if r.Memory.SwapTotal == 0 {
		info.Swap = i18n.Tr("health.noSwap", nil)
	} else {
		info.Swap = i18n.Tr("health.swap", i18n.Args{"used": sizeText(r.Memory.SwapTotal - r.Memory.SwapFree), "total": sizeText(r.Memory.SwapTotal)})
	}
	if r.Reboot && len(r.RebootPackages) > 0 {
		info.RebootDetail = i18n.Tr("health.rebootPackages", i18n.Args{"packages": strings.Join(r.RebootPackages, ", ")})
	}
	return info
}

// sizeText formats a byte count, e.g. "12.3 GiB".
func sizeText(n uint64) string {
	return appstack.HumanSize(int64(n)) //nolint:gosec // sizes of real disks fit in an int64
}

// uptimeText formats an uptime as days and hours, or hours and minutes
// under a day; "" when unknown.
func uptimeText(d time.Duration) string {
	if d <= 0 {
		return ""
	}
	days := int(d / (24 * time.Hour))
	hours := int(d/time.Hour) % 24
	if days > 0 {
		return i18n.Tr("health.uptimeDays", i18n.Args{"days": strconv.Itoa(days), "hours": strconv.Itoa(hours)})
	}
	return i18n.Tr("health.uptimeHours", i18n.Args{"hours": strconv.Itoa(hours), "minutes": strconv.Itoa(int(d/time.Minute) % 60)})
}

// runSystemDiagnose is replaced in tests.
var runSystemDiagnose = diagnose.Run

// GetSystemDiagnostics checks the system (package manager, broken
// packages, disk space, pending restart, PolicyKit agent, Flathub and the
// post-install profile) without changing anything.
func (h *SystemHomeService) GetSystemDiagnostics() []DiagnosticRow {
	label := ""
	if profile := detectPostinstallProfile(); profile != nil {
		label = profile.Label
	}
	checks := runSystemDiagnose(context.Background(), h.exe, label)
	rows := make([]DiagnosticRow, 0, len(checks))
	for _, c := range checks {
		rows = append(rows, DiagnosticRow{ID: c.ID, Level: c.Level, Title: c.Title, Detail: c.Detail, Action: c.Action})
	}
	return rows
}
