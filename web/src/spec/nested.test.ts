import { describe, expect, it } from "vite-plus/test";
import { nestedContent } from "./nested";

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
