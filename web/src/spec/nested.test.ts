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
  it("is the blocks after its action, its date and the findings it names, by its ID", () => {
    const head = (id: string, action: string) =>
      `<h4 data-line="1">${id}</h4><p><strong>${action}</strong></p><p><em>2026-12-15 · local · a1b2c3d</em></p>`;
    const html = [
      "<h3>Evidence</h3>",
      head("EV-001", "Observed"),
      "<p>Before.</p><table><tbody><tr><td>one</td></tr></tbody></table>",
      head("EV-002", "Completed"),
      "<p><strong>Findings</strong> REV-001</p><p>Fixed.</p>",
      head("EV-003", "Observed"),
      "<p><strong>Requirements</strong> are clear.</p>",
      "<h2>M02: Next</h2><p>Not an entry.</p>",
    ].join("");
    const said = entryContent(html);
    expect([...said.keys()]).toEqual(["EV-001", "EV-002", "EV-003"]);
    expect(said.get("EV-001")?.html).toBe(
      "<p>Before.</p><table><tbody><tr><td>one</td></tr></tbody></table>",
    );
    expect(said.get("EV-002")?.html).toBe("<p>Fixed.</p>");
    expect(said.get("EV-003")?.html).toBe("<p><strong>Requirements</strong> are clear.</p>");
  });

  it("matches the text the inspection gives each entry of a record", () => {
    const { execution } = goldens.expire.records;
    const said = entryContent(execution.html);
    const holder = document.createElement("div");
    expect(
      execution.events.map((event) => {
        holder.innerHTML = said.get(event.id)!.html;
        return holder.textContent;
      }),
    ).toEqual(execution.events.map((event) => event.text));
  });
});
