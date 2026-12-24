// @vitest-environment jsdom
import { expect, test } from "vitest";

import { appendChildren, el } from "../src/dom.ts";

test("el creates elements with attributes, properties, and children", () => {
  const input = el("input", {
    checked: true,
    class: "mr-1",
    dataset: { kind: "test" },
    disabled: true,
    style: { color: "red" },
    type: "checkbox",
    value: "hello",
  });

  expect(input.type).toBe("checkbox");
  expect(input.checked).toBe(true);
  expect(input.disabled).toBe(true);
  expect(input.value).toBe("hello");
  expect(input.className).toBe("mr-1");
  expect(input.dataset.kind).toBe("test");
  expect(input.style.color).toBe("red");

  const hidden = el("div", { hidden: true });
  expect(hidden.hasAttribute("hidden")).toBe(true);

  const tree = el("div", { id: "root" }, "Hello ", null, false, [
    el("span", { class: "child" }, el("b", {}, "world")),
  ]);
  expect(tree.id).toBe("root");
  expect(tree.textContent).toBe("Hello world");
  expect(tree.querySelector(".child b")?.textContent).toBe("world");
});

test("appendChildren ignores empty values and appends nodes", () => {
  const parent = document.createElement("div");
  appendChildren(parent, ["a", null, false, el("span", {}, "b")]);

  expect(parent.textContent).toBe("ab");
  expect(parent.querySelector("span")?.textContent).toBe("b");
});
