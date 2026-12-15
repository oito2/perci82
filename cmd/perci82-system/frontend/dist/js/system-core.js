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

// Perci82 System plumbing: the DOM references of its screens and the
// memoized post-install profile.
//
// Classic script (not a module): shares one global scope with the other
// scripts under js/.
"use strict";

const contentDesc = document.getElementById("content-desc");
const simpleSystemLabel = document.getElementById("simple-system-label");
const btnExecutar = document.getElementById("btn-executar");
const executarHint = document.getElementById("executar-hint");
const simpleContainer = document.getElementById("simple-container");
const postinstallContainer = document.getElementById("postinstall-container");
const postinstallUnsupported = document.getElementById("postinstall-unsupported");
const postinstallSupported = document.getElementById("postinstall-supported");
const postinstallTitle = document.getElementById("postinstall-title");
const postinstallActionsList = document.getElementById("postinstall-actions");
const dashboardSystemLabel = document.getElementById("dashboard-system-label");
const scFlatpak = document.getElementById("sc-flatpak");

// getPostinstallProfile memoizes App.GetPostinstallProfile — the detected
// distribution can't change while the application runs, and three screens
// read it. A failed call isn't cached, and a language switch drops it (its
// labels are translated).
let postinstallProfilePromise = null;
onLocaleChange(function () { postinstallProfilePromise = null; });
function getPostinstallProfile() {
  if (!postinstallProfilePromise) {
    postinstallProfilePromise = App.GetPostinstallProfile().catch(function (err) {
      postinstallProfilePromise = null;
      throw err;
    });
  }
  return postinstallProfilePromise;
}

const suOptJournal = document.getElementById("su-opt-journal");
const suOptAutoremove = document.getElementById("su-opt-autoremove");
const suOptSnapshot = document.getElementById("su-opt-snapshot");
const suOptSnapshotReason = document.getElementById("su-opt-snapshot-reason");
const suOptFirmware = document.getElementById("su-opt-firmware");
const suOptFirmwareReason = document.getElementById("su-opt-firmware-reason");
const suPreviewStatus = document.getElementById("su-preview-status");
const btnSuPreview = document.getElementById("btn-su-preview");
const suPreviewLists = document.getElementById("su-preview-lists");
const suPreviewGroups = document.getElementById("su-preview-groups");
const btnPiPending = document.getElementById("btn-pi-pending");
const piPendingStatus = document.getElementById("pi-pending-status");
const piPendingList = document.getElementById("pi-pending-list");
const tabLabelFlathubSearch = document.getElementById("tab-label-flathub-search");
const tabLabelFlatpakInstalled = document.getElementById("tab-label-flatpak-installed");
const flathubForm = document.getElementById("flathub-form");
const flathubQuery = document.getElementById("flathub-query");
const btnFlathubSearch = document.getElementById("btn-flathub-search");
const flathubStatus = document.getElementById("flathub-status");
const flathubResults = document.getElementById("flathub-results");
const flatpakInstalled = document.getElementById("flatpak-installed");
const flatpakInstalledStatus = document.getElementById("flatpak-installed-status");
