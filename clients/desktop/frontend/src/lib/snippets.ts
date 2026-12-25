export interface Snippet {
  label: string;
  key: "select" | "exclude" | "steps" | "use";
  /** The list item, or the value of use. */
  item: string;
}

const step = (label: string, action: string, where = "") => ({
  label,
  key: "steps" as const,
  item: where ? `${action}\n    where: "${where}"` : action,
});

export const snippets: Snippet[] = [
  { label: "select", key: "select", item: '"type=vless,ss"' },
  { label: "exclude", key: "exclude", item: '"tag~*test*"' },
  step("urltest", "urltest: { tag: fast }", "tag~NL-*"),
  step("detour", "detour: { via: fast }", "source=work"),
  step("override vless-uuid", "override: { vless-uuid: 00000000-0000-0000-0000-000000000000 }", "type=vless"),
  step("override ss-pass", "override: { ss-pass: password }", "type=ss"),
  step("override tls-sni", "override: { tls-sni: cdn.example.com }", "security=tls"),
  step("override tls-insecure", "override: { tls-insecure: true }", "security=tls"),
  step("override tls-verify-name-from-sni", "override: { tls-verify-name-from-sni: true }", "security=tls"),
  step("override resolve-dns", "override: { resolve-dns: true }"),
  { label: "use", key: "use", item: "{ tag: NL-1 }" },
];

/**
 * Adds a snippet at the end of its block, or of the file if there is none.
 * Returns null if the text cannot take it without breaking.
 */
export function insert(text: string, { key, item }: Snippet): string | null {
  const lines = text.replace(/\n+$/, "").split("\n");
  if (lines.length === 1 && !lines[0]) lines.pop();
  const start = lines.findIndex((line) => line.startsWith(`${key}:`));
  if (key === "use") {
    return start < 0 ? [...lines, `use: ${item}`, ""].join("\n") : null;
  }
  if (start < 0) return [...lines, `${key}:`, `  - ${item}`, ""].join("\n");

  const inline = lines[start].match(/^[a-z]+:\s*\[(.*)\]\s*$/);
  if (inline) {
    if (!inline[1].trim()) lines[start] = `${key}:`;
    else if (key === "steps") return null;
    else {
      lines[start] = `${key}: [${inline[1]}, ${item}]`;
      return [...lines, ""].join("\n");
    }
  }
  let end = start + 1;
  while (end < lines.length && !/^[A-Za-z]/.test(lines[end])) end++;
  while (end > start + 1 && !lines[end - 1].trim()) end--;
  const indent = lines.slice(start + 1, end).join("\n").match(/^( *)- /m)?.[1] ?? "  ";
  lines.splice(end, 0, `${indent}- ${item.replace(/\n {4}/g, `\n${indent}  `)}`);
  return [...lines, ""].join("\n");
}
