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

import "testing"

// Values the frontend sends that name no server, skill set or program are
// refused before anything runs.
func TestModelingService_RefusesUnknownValues(t *testing.T) {
	isolateActions(t)
	b, _ := newTestBase(t)
	m := &ModelingService{*b}
	if err := m.SetBlenderMCP("other"); err == nil {
		t.Error("SetBlenderMCP accepted an unknown server")
	}
	if err := m.RunSkillSet("../x", true); err == nil {
		t.Error("RunSkillSet accepted an unknown set")
	}
}

func TestModelingService_RefusesUnknownProgram(t *testing.T) {
	isolateActions(t)
	b, rec := newTestBase(t)
	if err := (&ModelingService{*b}).RunModelingProgram("firefox", "install"); err != nil {
		t.Fatalf("refused before starting: %v", err)
	}
	if _, done := rec.wait(t); done["ok"] == true {
		t.Error("an unknown program was run")
	}
}

// GetModelingInfo lists both programs, both agents and every skill set.
func TestModelingService_Info(t *testing.T) {
	isolateActions(t)
	b, _ := newTestBase(t)
	info := (&ModelingService{*b}).GetModelingInfo()
	if len(info.Programs) != 2 || len(info.Agents) != 2 || len(info.SkillSets) != 3 {
		t.Fatalf("got %+v", info)
	}
	if info.Programs[0].Installed || info.BlenderMCP != "" || info.AIToolkitMCP {
		t.Errorf("an empty home reads as set up: %+v", info)
	}
}
