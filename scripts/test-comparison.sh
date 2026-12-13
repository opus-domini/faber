#!/usr/bin/env bash
# Run against Faber's own portal with make docs-serve.
set -euo pipefail

session="$(agent-browser session id --scope worktree --prefix faber-comparison-test)"
browser() {
	agent-browser --session "$session" "$@"
}
trap 'browser close >/dev/null' EXIT

browser open "$1/#/getting-started/comparison"
browser set viewport 1280 800
browser wait --fn 'document.querySelector(".comparison-views button") && document.fonts.status === "loaded"'
browser eval '
	const table = document.querySelector(".workflow-comparison table");
	const visible = element => element.getClientRects().length > 0;
	const products = Array.from(table.tHead.rows[0].cells).slice(1);
	const buttons = document.querySelectorAll(".comparison-views button");
	const notes = [...document.querySelectorAll(".comparison-notes li")];
	const rows = [...table.tBodies[0].rows];
	if (products.length !== 5 || products.length !== buttons.length || !rows.length) throw Error("Incomplete matrix");
	if (table.scrollWidth > table.clientWidth || table.getBoundingClientRect().right > innerWidth) throw Error("Desktop overflow");
	for (const [index, product] of products.entries()) {
		if (!index) continue;
		buttons[index].click();
		const pair = products.filter(visible);
		const summary = notes.filter(visible);
		if (pair.length !== 2 || pair[0].textContent !== "Faber" || pair[1] !== product) throw Error("Wrong columns");
		if (summary.length !== 1 || !summary[0].innerText.startsWith(product.textContent)) throw Error("Wrong summary");
		if (!rows.some(visible)) throw Error("Empty comparison");
		for (const row of rows) {
			const differs = row.cells[1].textContent !== row.cells[product.cellIndex].textContent;
			if (visible(row) !== differs) throw Error("Wrong row for " + product.textContent + " / " + row.cells[0].innerText);
			if (differs && [...row.cells].filter(visible).length !== 3) throw Error("Unexpected visible cells");
		}
	}
	buttons[0].click();
	if (![...products, ...notes, ...rows].every(visible) || table.querySelector("[hidden]")) throw Error("Reset failed");
'
browser set viewport 390 844
browser focus '.comparison-views button:nth-child(3)'
browser press Enter
browser wait --fn 'document.querySelector(".comparison-views button:nth-child(3)").ariaPressed === "true"'
browser eval '
	const cells = [...document.querySelectorAll(".workflow-comparison td[data-label]")].filter(cell => cell.offsetWidth);
	const labels = new Set(cells.map(cell => cell.dataset.label));
	if (labels.size !== 2 || !labels.has("Faber") || !labels.has("OpenSpec")) throw Error("Wrong mobile labels");
'
# On a phone, scrolled text must never show behind the fixed menu button.
browser eval '
	scrollTo(0, 600);
	const bar = getComputedStyle(document.querySelector(".content"), "::before");
	const menu = document.querySelector(".sidebar-toggle");
	if (bar.position !== "fixed" || !bar.backgroundColor.startsWith("rgb(") || parseFloat(bar.height) < menu.getBoundingClientRect().bottom)
		throw Error("The menu button needs an opaque bar behind it");
	if (menu.getAttribute("aria-expanded") !== "false") throw Error("The closed drawer should be announced as collapsed");
'
