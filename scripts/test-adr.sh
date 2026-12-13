#!/usr/bin/env bash
# Run against Faber or a generated portal. Read the destination from the sidebar.
set -euo pipefail

session="$(agent-browser session id --scope worktree --prefix faber-adr-test)"
browser() {
	agent-browser --session "$session" "$@"
}
trap 'browser close >/dev/null' EXIT

browser open "$1/#/"
browser set viewport 1440 900
browser wait --fn 'document.querySelector(".sidebar-nav a[data-adr-count]") !== null'
browser eval '
	const indexes = document.querySelectorAll(".sidebar-nav a[data-adr-index]");
	if (indexes.length !== 1) throw Error("Expected one decision index");
	window.indexHash = indexes[0].hash;
	window.recordCount = Number(indexes[0].dataset.adrCount);
'
browser click '.sidebar-nav a[data-adr-index]'
browser wait --fn 'location.hash === indexHash && !!document.querySelector(".adr-filter-input")'
browser eval '
	document.querySelector(".adr-window-bar:not([hidden]) .adr-action-btn:last-child")?.click();
	const links = [...document.querySelectorAll(".adr-decision-link")];
	if (!links.length || links.length !== recordCount) throw Error("Sidebar count disagrees with the catalog");
	if (links.some(link => !link.hash.startsWith(indexHash))) throw Error("A record links outside its directory");
	window.firstRecord = links.find(link => link.hash.includes("/0001-")).hash;
'
browser fill '.adr-filter-input' '0001'
browser click '.adr-decision-link[href*="/0001-"]'
browser wait --fn 'location.hash === firstRecord && !!document.querySelector(".adr-meta-card")'
browser eval '
	for (const selector of [".adr-breadcrumb-back", ".adr-footer-index a"]) {
		if (document.querySelector(selector)?.hash !== indexHash) throw Error("Broken return link " + selector);
	}
	const next = document.querySelector(".adr-pager-next");
	if (recordCount > 1 && !next?.hash.startsWith(indexHash)) throw Error("Broken next link");
	if (recordCount === 1 && next) throw Error("Single record has a next link");
'
browser click '.adr-breadcrumb-back'
browser wait --fn 'location.hash === indexHash && document.querySelector(".adr-filter-input")?.value === "0001"'
browser fill '.search input' 'ADR 0001'
browser wait --fn 'document.querySelector(".results-panel a")?.hash.split("?")[0] === firstRecord'
browser press Enter
browser wait --fn 'location.hash.split("?")[0] === firstRecord && !!document.querySelector(".adr-breadcrumb")'
