import { describe, expect, it } from "vite-plus/test";
import { goldens } from "../testing/test-goldens";
import { entryContent, nestedContent, resultContent } from "./nested";

describe("the content under an item", () => {
  it("retains supporting paragraphs exactly once without counting them as list entries", () => {
    const html =
      '<ol><li data-line="15"><p>Short title</p><p>Verify the <code>timeout</code>.</p></li></ol>';
    expect(nestedContent(html).get(15)).toEqual({
      html: "<p>Verify the <code>timeout</code>.</p>",
      count: 0,
    });
  });

  it("are found by the line of the item, with the entries of their first level counted", () => {
    const html = [
      '<ul data-line="3">',
      '<li data-line="3">Write the tests:<ul data-line="4"><li data-line="4">one<ul><li>deeper</li></ul></li><li data-line="6">two</li></ul></li>',
      '<li data-line="7">Run them.</li>',
      '<li data-line="8">Check:<ol data-line="9"><li>a</li></ol><ul><li>b</li><li>c</li></ul></li>',
      "</ul>",
    ].join("");
    const lists = nestedContent(html);
    // Each item that holds a list is found, at any depth.
    expect([...lists.keys()]).toEqual([3, 4, 8]);
    expect(lists.get(4)).toEqual({ html: "<ul><li>deeper</li></ul>", count: 1 });
    expect(lists.get(3)?.count).toBe(2);
    expect(lists.get(3)?.html).toBe(
      '<ul data-line="4"><li data-line="4">one<ul><li>deeper</li></ul></li><li data-line="6">two</li></ul>',
    );
    // An item that holds an ordered and an unordered list counts both.
    expect(lists.get(8)?.count).toBe(3);
    expect(lists.get(8)?.html).toBe(
      '<ol data-line="9"><li>a</li></ol><ul><li>b</li><li>c</li></ul>',
    );
  });

  it("keep the lines the writer went on with after the first one of the item", () => {
    const html = [
      '<ul data-line="3">',
      '<li data-line="3">M01.VAL01: Run the test.\nExercise <code>a\nb</code> on copies.\nThen repeat.</li>',
      '<li data-line="6">M01.VAL02: Run it.\nThen:\n<ul data-line="8"><li data-line="8">one</li></ul>\n</li>',
      '<li data-line="9"><p data-line="9">M01.VAL03: Run it.\nTwice.</p><p>And wait.</p></li>',
      '<li data-line="13">M01.VAL04: Read <strong>all\nof it</strong> now.</li>',
      '<li data-line="15">M01.VAL05: No more.\n<ul data-line="16"><li data-line="16">one\ntwo</li></ul>\n</li>',
      "</ul>",
    ].join("\n");
    const details = nestedContent(html);
    expect(details.get(3)).toEqual({
      html: "<p>Exercise <code>a\nb</code> on copies.\nThen repeat.</p>",
      count: 0,
    });
    expect(details.get(6)).toEqual({
      html: '<p>Then:\n</p><ul data-line="8"><li data-line="8">one</li></ul>',
      count: 1,
    });
    expect(details.get(9)?.html).toBe("<p>Twice.</p><p>And wait.</p>");
    expect(details.get(13)?.html).toBe("<p><strong>of it</strong> now.</p>");
    expect(details.get(15)?.html).toBe('<ul data-line="16"><li data-line="16">one\ntwo</li></ul>');
  });

  it("are none for a record whose items hold none", () => {
    expect(nestedContent('<ul><li data-line="1">only <code>text</code></li></ul>').size).toBe(0);
    expect(nestedContent("").size).toBe(0);
  });

  it("are read once for each record, though a view reads two in turn", () => {
    const plan = '<ul><li data-line="2">Plan:<ul><li>a</li></ul></li></ul>';
    const review = '<ul><li data-line="9">Review:<ol><li>b</li><li>c</li></ol></li></ul>';
    const first = nestedContent(plan);
    expect(nestedContent(review).get(9)?.count).toBe(2);
    expect(nestedContent(plan)).toBe(first);
    expect(nestedContent(review)).toBe(nestedContent(review));
  });
});

describe("the content under a result", () => {
  it("leaves out the lines of its paragraph, which its text already joins", () => {
    const html = [
      '<ul data-line="3">',
      '<li data-line="3">AC-01: FAIL — The check passes\nonly without a cache.</li>',
      '<li data-line="5">AC-02: PASS — Both hold:\nthe first.\n<ul data-line="7"><li>one</li></ul>\n</li>',
      "</ul>",
    ].join("\n");
    expect([...resultContent(html)]).toEqual([
      [5, { html: '<ul data-line="7"><li>one</li></ul>', count: 1 }],
    ]);
  });
});

describe("what an entry of the execution says", () => {
  it("is the text of each line and the blocks under them, by its ID", () => {
    const html = [
      '<h2 data-line="1">2. Evidence</h2>',
      '<h3 data-line="3">EV-001</h3><p data-line="5"><strong>A title: with a colon</strong></p>',
      '<ul data-line="7">',
      '<li data-line="7"><strong>Recorded</strong> 2026-12-15 on a1b2c3d</li>',
      '<li data-line="8"><strong>Done</strong> M01.TASK01</li>',
      '<li data-line="9"><strong>Passed</strong> M01.VAL01 (REV-001): <code>a: b</code> ran: twice.</li>',
      "</ul>",
      "<p>Before.</p><table><tbody><tr><td>one</td></tr></tbody></table>",
      '<h3 data-line="14">EV-002</h3><p data-line="16"><strong>Another</strong></p>',
      '<ul data-line="18"><li data-line="18"><strong>Recorded</strong> 2026-12-15</li></ul>',
    ].join("");
    const said = entryContent(html);
    expect([...said.keys()]).toEqual(["EV-001", "EV-002"]);
    expect([...said.get("EV-001")!.lines]).toEqual([[9, "<p><code>a: b</code> ran: twice.</p>"]]);
    expect(said.get("EV-001")!.html).toBe(
      "<p>Before.</p><table><tbody><tr><td>one</td></tr></tbody></table>",
    );
    expect(said.get("EV-002")).toEqual({ lines: new Map(), html: "" });
  });

  it("holds each line the inspection reads with a text, and the text of the entry", () => {
    const { execution } = goldens.expire.records;
    const said = entryContent(execution.html);
    for (const event of execution.events) {
      const written = event.outcomes.filter(({ text }) => text).map(({ line }) => line);
      expect([...said.get(event.id)!.lines.keys()], event.id).toEqual(written);
      expect(said.get(event.id)!.html !== "", event.id).toBe(event.text !== "");
    }
    // The text of a record stays text.
    expect(said.get("EV-002")!.lines.get(53)).toBe(
      "<p>The sweep read the clock twice; see &lt;script&gt;alert(1)&lt;/script&gt;.</p>",
    );
  });
});
