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

// "Sobre": the OITO2 APPS logo, the application's name, version and
// description, its copyright and license, the project links and the
// third-party credits (App.GetAboutInfo).
//
// Classic script (not a module): shares one global scope with the other
// scripts under js/.

const aboutContainer = document.getElementById("about-container");
const aboutName = document.getElementById("about-name");
const aboutVersion = document.getElementById("about-version");
const aboutDesc = document.getElementById("about-desc");
const aboutCopyright = document.getElementById("about-copyright");
const aboutLicense = document.getElementById("about-license");
const aboutLinks = document.getElementById("about-links");
const aboutCredits = document.getElementById("about-credits");

// aboutInfo holds the last GetAboutInfo answer, for the license link.
let aboutInfo = null;

// ABOUT_LINK_LABELS maps each project link ID to the key of its label.
const ABOUT_LINK_LABELS = {
  repository: "about.link.repository",
  docs: "about.link.docs",
  issues: "about.link.issues",
  changelog: "about.link.changelog",
};

// aboutLinkButton returns a button that opens url in the browser.
function aboutLinkButton(label, url) {
  const btn = document.createElement("button");
  btn.type = "button";
  btn.className = "btn btn-outline btn-sm";
  btn.textContent = label;
  btn.title = url;
  btn.addEventListener("click", function () { Browser.OpenURL(url); });
  return btn;
}

// buildAboutCreditRow returns the credits table row of one component: its
// name (a link to its site), version and license.
function buildAboutCreditRow(credit) {
  const tr = document.createElement("tr");
  const tdName = document.createElement("td");
  const link = document.createElement("a");
  link.className = "link link-hover";
  link.href = "#";
  link.textContent = credit.name;
  link.title = credit.url;
  link.addEventListener("click", function (ev) {
    ev.preventDefault();
    Browser.OpenURL(credit.url);
  });
  tdName.appendChild(link);
  tr.appendChild(tdName);
  const tdVersion = document.createElement("td");
  tdVersion.textContent = credit.version || "—";
  tr.appendChild(tdVersion);
  const tdLicense = document.createElement("td");
  tdLicense.textContent = credit.license;
  tr.appendChild(tdLicense);
  return tr;
}

// renderAboutScreen fills the screen from App.GetAboutInfo.
function renderAboutScreen() {
  App.GetAboutInfo().then(function (info) {
    aboutInfo = info;
    aboutName.textContent = info.name;
    aboutVersion.textContent = t("about.version", { version: info.version });
    aboutDesc.textContent = info.description;
    aboutCopyright.textContent = info.copyright;
    aboutLicense.textContent = info.license;
    aboutLinks.innerHTML = "";
    (info.links || []).forEach(function (l) {
      aboutLinks.appendChild(aboutLinkButton(ABOUT_LINK_LABELS[l.id] ? t(ABOUT_LINK_LABELS[l.id]) : l.id, l.url));
    });
    aboutCredits.innerHTML = "";
    (info.credits || []).forEach(function (c) { aboutCredits.appendChild(buildAboutCreditRow(c)); });
  }).catch(function (err) { openError(errorText(err)); });
}

aboutLicense.addEventListener("click", function (ev) {
  ev.preventDefault();
  if (aboutInfo) Browser.OpenURL(aboutInfo.licenseUrl);
});

// A language switch rewrites the description and the link labels.
onLocaleChange(function () {
  if (!aboutContainer.classList.contains("hidden")) renderAboutScreen();
});

SCREENS["about"] = { el: aboutContainer, noTerminal: true, render: renderAboutScreen };
