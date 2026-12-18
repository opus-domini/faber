#!/usr/bin/env bash
# Run against a local Docsify server started with make docs-serve.
set -euo pipefail

session="$(agent-browser session id --scope worktree --prefix faber-mermaid)"
browser() {
	agent-browser --session "$session" "$@"
}
trap 'browser close >/dev/null' EXIT

browser open "$1/#/workflow/harness"
browser set viewport 1280 900
browser wait --fn 'document.querySelector("#main .mermaid-frame .mermaid > svg") && document.fonts.status === "loaded"'
browser eval '
	window.diagram = document.querySelector("#main .mermaid-frame .mermaid");
	diagram.scrollIntoView({block: "center", behavior: "instant"});
	window.drawing = () => diagram.querySelector("svg").getBoundingClientRect();
	window.start = drawing();
	window.fullscreen = () => Boolean(document.querySelector(".mermaid-lightbox:not([hidden])"));
	window.cursor = () => getComputedStyle(document.elementFromPoint(start.x + start.width/2, start.y + start.height/2)).cursor;
	if (cursor() !== "grab") throw Error("Expected a grab cursor");
	if (!getComputedStyle(diagram.querySelector(".node text")).fontFamily.includes("Inter"))
		throw Error("The diagram was drawn without the site theme");
'
x="$(browser eval 'Math.round(start.x + start.width/2)')"
y="$(browser eval 'Math.round(start.y + start.height/2)')"
browser mouse move "$x" "$y"
browser mouse down left
browser mouse up left
browser eval 'if (fullscreen()) throw Error("A diagram click opened fullscreen")'

browser mouse down left
browser eval 'if (cursor() !== "grabbing") throw Error("Expected a grabbing cursor")'
browser mouse move "$((x + 48))" "$((y + 32))" --steps 8
browser mouse up left
browser eval '
	if (fullscreen() || cursor() !== "grab") throw Error("Drag did not end inline");
	if (Math.abs(drawing().x - start.x - 48) > 1 || Math.abs(drawing().y - start.y - 32) > 1)
		throw Error("Drawing did not follow the pointer at 100%");
'
browser find role button click --name "Reset zoom"
browser eval '
	if (Math.abs(drawing().x - start.x) > 1 || Math.abs(drawing().y - start.y) > 1)
		throw Error("Reset did not recenter the drawing");
'
# At 150% the wide harness diagram has room for a 24 px drag on both axes.
browser find role button click --name "Zoom in"
browser find role button click --name "Zoom in"
browser eval '
	window.zoomed = drawing();
	if (zoomed.width <= start.width) throw Error("Zoom did not enlarge the drawing");
	if (diagram.scrollWidth - diagram.clientWidth - diagram.scrollLeft < 24 ||
	    diagram.scrollHeight - diagram.clientHeight - diagram.scrollTop < 24)
		throw Error("The zoomed drawing has too little room for the test drag");
'
browser mouse move "$x" "$y"
browser mouse down left
browser mouse move "$((x - 24))" "$((y - 24))" --steps 4
browser mouse up left
browser eval '
	if (fullscreen() || Math.abs(drawing().x - zoomed.x + 24) > 1 || Math.abs(drawing().y - zoomed.y + 24) > 1)
		throw Error("Zoomed drawing did not follow the pointer");
'
browser find role button click --name "Open fullscreen zoom view"
browser wait --fn 'fullscreen()'
# A trackpad sends many small wheel deltas: the zoom follows their size instead of jumping a step per event.
browser eval '
	const stage = document.querySelector(".mermaid-lightbox-stage");
	const zoom = () => parseInt(document.querySelector(".mermaid-lightbox [aria-label=\"Reset zoom\"]").textContent, 10);
	const wheel = deltaY => stage.dispatchEvent(new WheelEvent("wheel",
		{deltaY, bubbles: true, cancelable: true, clientX: innerWidth / 2, clientY: innerHeight / 2}));
	const fitted = zoom();
	wheel(0);
	if (zoom() !== fitted) throw Error("A wheel event without vertical movement zoomed the drawing");
	for (let i = 0; i < 12; i++) wheel(-4);
	const gentle = zoom() / fitted;
	if (gentle <= 1 || gentle > 1.15) throw Error("Twelve small wheel deltas zoomed by x" + gentle);
	wheel(-100);
	if (zoom() / fitted < gentle * 1.1) throw Error("A full wheel notch should zoom further than a small delta");
	window.panned = document.querySelector(".mermaid-lightbox-canvas").style.transform;
'
browser press ArrowRight
browser eval '
	if (document.querySelector(".mermaid-lightbox-canvas").style.transform === panned)
		throw Error("An arrow key should pan the fullscreen drawing");
'
browser press Escape
browser wait --fn '!fullscreen() && document.activeElement.title === "Open fullscreen zoom view"'

# A laptop reader can see both the decision and its evidence in one viewport.
browser set viewport 1366 768
browser open "$1/#/workflow/sessions"
browser wait --fn 'document.querySelectorAll("#main .guide-pair .mermaid > svg").length === 2 && document.fonts.status === "loaded"'
browser eval '
	window.checkPair = (pair, evidence) => {
		const frame = pair.querySelector(".mermaid-frame").getBoundingClientRect();
		const text = pair.querySelector(evidence).getBoundingClientRect();
		if (text.right >= frame.left || text.bottom < frame.top || text.top > frame.bottom)
			throw Error("The diagram and example should appear side by side");
		if (Math.min(frame.top, text.top) < 0 || Math.max(frame.bottom, text.bottom) > innerHeight)
			throw Error("The diagram and evidence should fit in one laptop viewport");
		const svg = pair.querySelector(".mermaid > svg");
		if (!svg.querySelector("title")?.textContent || !svg.querySelector("desc")?.textContent)
			throw Error("The diagram needs a title and a text description");
	};
	const first = document.querySelector("#main .guide-pair");
	first.scrollIntoView({block: "center", behavior: "instant"});
	checkPair(first, "p.callout.important");
'
# Reach the link with the keyboard, so the focus ring is the one a keyboard reader gets.
browser focus '#main a[href$="?id=resume-without-guessing"]'
browser press Shift+Tab
browser press Tab
browser eval '
	const link = document.activeElement;
	if (!link.hash?.endsWith("?id=resume-without-guessing") || getComputedStyle(link).outlineStyle === "none")
		throw Error("The resume link needs visible keyboard focus");
'
browser press Enter
# The page scrolls to the heading and slows down before it stops. The pair is measured at rest,
# with the heading on the line its scroll margin names.
browser wait --fn '(heading => location.hash.endsWith("?id=resume-without-guessing") && heading && Math.abs(heading.getBoundingClientRect().top - parseFloat(getComputedStyle(heading).scrollMarginTop)) < 1)(document.querySelector("#resume-without-guessing"))'
browser eval '
	const pair = document.querySelectorAll("#main .guide-pair")[1];
	checkPair(pair, "pre");
	const command = pair.querySelector("pre code");
	if (!command.textContent.includes("faber status expire-stale-reservations") || command.scrollWidth > command.clientWidth)
		throw Error("The handoff command must be readable without horizontal scrolling");
'

# Return immediately from the home page's worked example, while its anchor settles.
browser open "$1/#/"
browser wait --fn 'document.querySelector("#main .mermaid-frame svg") && document.querySelector("#main a[href*=proportionality-tracks]")'
browser click '#main a[href*="proportionality-tracks"]'
browser wait --fn 'document.querySelector("#proportionality-tracks") && scrollY > 0 && document.querySelector("#main .mermaid-frame svg")'
browser click '.sidebar-nav a[href="#/"]'
browser wait --fn 'location.hash === "#/" && document.querySelector("#main .learning-paths") && document.querySelector("#main .mermaid-frame svg")'
# The old page can still move the viewport until the anchor animation completes.
browser wait --fn 'scrollY === 0 && document.querySelector("#main h1").getBoundingClientRect().top >= 0' --timeout 2500
browser eval '
	if (document.querySelector("#main .mermaid-frame").getBoundingClientRect().bottom > innerHeight)
		throw Error("The introduction and the workflow diagram must fit in one laptop viewport");
'

# The UI walkthrough should be reachable from the landing page. Check the pictures
# after Docsify has resolved their paths from both the root and a nested guide.
browser wait --fn 'document.querySelector("#main img[src$=\"reservation-overview.png\"]")?.naturalWidth > 0'
browser click '#main .learning-paths a[href="#/guides/spec-ui"]'
browser wait --fn 'document.querySelector("#check-the-reservation-rule") && document.querySelector("#follow-a-repair-through-review")'
for view in trace review; do
	browser wait --fn "document.querySelector('#main img[src$=\"reservation-$view.png\"]')?.naturalWidth > 0"
done

# The exercise should expose the decision before the reader opens the draft.
browser open "$1/#/guides/first-feature"
browser reload
browser wait --fn 'document.querySelector("#main .time-ruler") && document.fonts.status === "loaded"'
browser eval '
	const page = document.querySelectorAll(".sidebar-nav a[aria-current=page]");
	if (page.length !== 1 || page[0].hash !== "#/guides/first-feature")
		throw Error("The active article should be announced once");
	const outcomes = [...document.querySelectorAll(".time-ruler dd strong")];
	if (outcomes.map(e => e.textContent).join() !== "Accept,Reject,Reject")
		throw Error("The lab must show the deadline and both neighbors");
	const decision = document.querySelector("#main p.callout.important");
	for (const element of [document.querySelector("#main h1"), ...outcomes, decision]) {
		const box = element.getBoundingClientRect();
		if (!box.width || box.top < 0 || box.bottom > innerHeight)
			throw Error("The question and the decision should fit a laptop viewport");
	}
	if (getComputedStyle(decision).borderLeftStyle !== "solid")
		throw Error("The decision should stand out as a notice");
'
browser press Tab
# shellcheck disable=SC2016 # JavaScript interpolates the labels in the error message.
browser eval '
	const skip = document.activeElement;
	if (!skip.matches("#skip-to-content") || skip.getBoundingClientRect().top < 0)
		throw Error("The first keyboard action should bypass navigation");
	// This site is in English, and so are the two controls the portal names itself.
	const control = document.querySelector(".sidebar-toggle-button");
	if (skip.textContent !== "Skip to content" || control.getAttribute("aria-label") !== "Hide navigation")
		throw Error(`The controls should speak English: "${skip.textContent}", "${control.getAttribute("aria-label")}"`);
'
browser press Enter
browser eval 'if (!document.activeElement.matches("#main h1")) throw Error("Content should receive focus")'
# Follow the tutorial to the plan and open its complete example, all from the keyboard.
browser focus '#main a[href$="/guides/plan-a-feature"]'
browser press Enter
browser wait --fn 'location.hash === "#/guides/plan-a-feature" && document.querySelector("#main details summary")'
browser focus '#main details summary'
browser press Enter
browser wait --fn 'document.querySelector("#main details[open] .code-copy-btn")'
browser eval '
	const plan = document.querySelector("#main details pre code");
	if (!plan.textContent.includes("M01.VAL02 (AC-02)") || plan.scrollWidth > plan.clientWidth)
		throw Error("The complete example should expose the untested clients without horizontal scrolling");
	if (document.querySelector(".sidebar-nav a[aria-current=page]")?.hash !== "#/guides/plan-a-feature")
		throw Error("The current page should follow the keyboard jump");
'

# Readers who ask for less motion get the same drawings: Mermaid still measures every label at its final size.
browser set media reduced-motion
browser open "$1/#/workflow/lifecycle"
browser reload
browser wait --fn 'document.querySelector("#main .mermaid-frame .mermaid > svg") && document.fonts.status === "loaded"'
browser eval '
	if (!matchMedia("(prefers-reduced-motion: reduce)").matches) throw Error("Reduced motion is not emulated");
	const labels = [...document.querySelectorAll("#main .mermaid-frame .mermaid > svg .node text")];
	if (!labels.length || labels.some(label => label.getBoundingClientRect().height < 10))
		throw Error("Reduced motion left a diagram too small to read");
'

# Every diagram of the documentation is drawn at full size in its column on a laptop, with every
# label inside its node. Verify the actual SVG version against the UI dependency.
version="$(sed -n 's/.*"mermaid": "\([^"]*\)".*/\1/p' web/package.json)"
test -n "$version"
browser set viewport 1366 768
while read -r file; do
	route="${file#docs}"
	route="${route%README.md}"
	browser open about:blank
	browser open "$1/#${route%.md}"
	browser wait --fn 'document.fonts.status === "loaded" && document.querySelector("#main pre.mermaid") && !document.querySelector("#main pre[data-lang=mermaid], #main pre.mermaid-pending")'
	browser eval "(async () => {
		const page = await (await fetch('${file#docs/}')).text();
		const sources = [...page.matchAll(/^\`\`\`mermaid\n([^]*?)^\`\`\`/gm)].map(block => block[1]);
		const diagrams = [...document.querySelectorAll('#main pre.mermaid')];
		if (diagrams.length !== sources.length) throw Error('$file: ' + diagrams.length + ' diagrams for ' + sources.length + ' sources');
		for (const [index, diagram] of diagrams.entries()) {
			const where = '$file, diagram ' + (index + 1) + ': ';
			const svg = diagram.querySelector('svg');
			if (!svg || svg.classList.contains('mermaid-error')) throw Error(where + 'not drawn: ' + diagram.textContent.slice(-200));
			if (svg.dataset.mermaidVersion !== '$version') throw Error(where + 'unexpected Mermaid ' + svg.dataset.mermaidVersion);
			if (getComputedStyle(svg).padding !== '0px') throw Error(where + 'the frame padding was also applied to the SVG');
			const natural = svg.viewBox.baseVal.width, shown = svg.getBoundingClientRect().width;
			if (Math.abs(shown - natural) > 1) throw Error(where + Math.round(natural) + ' px wide, drawn at ' + Math.round(100 * shown / natural) + '%');
			const out = [...svg.querySelectorAll('g.node')].filter(node => {
				const shape = node.querySelector('rect, polygon, circle, path, ellipse'), label = node.querySelector('text');
				if (!shape || !label || !label.getBoundingClientRect().width) return false;
				const box = shape.getBoundingClientRect(), text = label.getBoundingClientRect();
				return text.left < box.left - 1 || text.right > box.right + 1 || text.top < box.top - 1 || text.bottom > box.bottom + 1;
			}).map(node => node.textContent.trim());
			if (out.length) throw Error(where + 'a label leaves its node: ' + out.join(', '));
			// Invisible links (~~~) arrange the ownership chart without drawing arrows.
			if (/^\s*(flowchart|stateDiagram)/m.test(sources[index]) && /-->|-\.->|==>/.test(sources[index]) && !svg.querySelector('.edgePaths path:not(.marker)'))
				throw Error(where + 'no edges drawn');
		}
	})()"
done < <(grep -rl '^```mermaid' docs --include='*.md' | sort)
