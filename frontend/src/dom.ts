type SimpleDomChild = string | number | null | undefined | false;

export type DomChild = Node | SimpleDomChild | DomChild[];

export interface DomAttributes {
  className?: string;
  class?: string;
  dataset?: Record<string, string | number | boolean>;
  style?: Partial<CSSStyleDeclaration> | string;
  [name: string]: unknown;
}

export function appendChildren(parent: Node, children: DomChild[]) {
  for (const child of children) {
    if (child === null || child === undefined || child === false) {
      continue;
    }

    if (Array.isArray(child)) {
      appendChildren(parent, child);
    } else if (child instanceof Node) {
      parent.appendChild(child);
    } else {
      parent.appendChild(document.createTextNode(String(child)));
    }
  }
}

export function el<K extends keyof HTMLElementTagNameMap>(
  tag: K,
  attributes: DomAttributes = {},
  ...children: DomChild[]
): HTMLElementTagNameMap[K] {
  const node = document.createElement(tag);

  for (const [name, value] of Object.entries(attributes)) {
    if (value === undefined || value === null || value === false) {
      continue;
    }

    if (name === "className" || name === "class") {
      node.className = String(value);
    } else if (name === "dataset" && typeof value === "object") {
      Object.assign(node.dataset, value);
    } else if (name === "style" && typeof value === "object") {
      Object.assign(node.style, value);
    } else if (
      (name === "checked" || name === "disabled" || name === "value") &&
      name in node
    ) {
      (node as unknown as Record<string, unknown>)[name] = value;
    } else if (value === true) {
      node.setAttribute(name, "");
    } else {
      node.setAttribute(name, String(value));
    }
  }

  appendChildren(node, children);
  return node;
}
