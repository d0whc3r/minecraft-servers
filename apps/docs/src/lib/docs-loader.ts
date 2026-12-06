import fs from "node:fs";
import path from "node:path";
import type { Loader } from "astro/loaders";

const REPO_URL = "https://github.com/d0whc3r/minecraft-servers";
const DOCS_DIR = path.resolve(process.cwd(), "../../docs");
const DOCS_BASE = (process.env.DOCS_BASE ?? "/minecraft-servers/docs").replace(/\/$/, "");

const GITHUB_ALERT_TO_STARLIGHT: Record<string, string> = {
  NOTE: "note",
  TIP: "tip",
  IMPORTANT: "note",
  WARNING: "caution",
  CAUTION: "danger",
};

function toStarlightId(relPath: string): string {
  const posixPath = relPath.split(path.sep).join("/");
  if (posixPath === "README.md") return "index";
  return posixPath
    .replace(/\.md$/i, "")
    .split("/")
    .map((segment) => segment.toLowerCase().replaceAll("_", "-"))
    .join("/");
}

function collectMarkdownFiles(dir: string, rootDir = dir): string[] {
  const entries = fs.readdirSync(dir, { withFileTypes: true });
  const files: string[] = [];
  for (const entry of entries) {
    const fullPath = path.join(dir, entry.name);
    if (entry.isDirectory()) {
      files.push(...collectMarkdownFiles(fullPath, rootDir));
    } else if (entry.isFile() && entry.name.endsWith(".md")) {
      files.push(path.relative(rootDir, fullPath));
    }
  }
  return files.sort((a, b) => a.localeCompare(b));
}

function stripInlineMarkdown(text: string): string {
  return text
    .replace(/\[([^\]]+)\]\([^)]+\)/g, "$1")
    .replace(/[`*_~]/g, "")
    .trim();
}

function extractTitleAndBody(
  raw: string,
  fallbackTitle: string,
): {
  title: string;
  description: string;
  body: string;
} {
  const lines = raw.replace(/\r\n/g, "\n").split("\n");
  let title = fallbackTitle;
  let bodyStartIndex = 0;

  for (let i = 0; i < lines.length; i++) {
    const match = lines[i].match(/^#\s+(.+)$/);
    if (match) {
      title = stripInlineMarkdown(match[1]);
      bodyStartIndex = i + 1;
      break;
    }
  }

  const bodyLines = lines.slice(bodyStartIndex);

  // Extract the first plain paragraph as the page description.
  const descLines: string[] = [];
  for (const line of bodyLines) {
    const trimmed = line.trim();
    if (!trimmed) {
      if (descLines.length > 0) break;
      continue;
    }
    if (
      trimmed.startsWith("#") ||
      trimmed.startsWith(">") ||
      trimmed.startsWith("- ") ||
      trimmed.startsWith("```") ||
      trimmed.startsWith("|")
    ) {
      if (descLines.length > 0) break;
      continue;
    }
    descLines.push(trimmed);
  }
  const description = stripInlineMarkdown(descLines.join(" ")).slice(0, 220);

  // Remove the manual top-of-file GitHub TOC block because Starlight renders its own accessible TOC.
  const cleanedLines: string[] = [];
  let inTopToc = false;
  let passedFirstH2 = false;
  for (let i = 0; i < bodyLines.length; i++) {
    const line = bodyLines[i];
    const trimmed = line.trim();
    if (/^##\s+Contents$/i.test(trimmed)) {
      inTopToc = true;
      continue;
    }
    if (/^##\s+/.test(trimmed)) {
      passedFirstH2 = true;
      inTopToc = false;
    }
    if (!passedFirstH2 && /^\s*-\s+\[[^\]]+\]\(#[^)]+\)\s*$/.test(line)) {
      inTopToc = true;
      continue;
    }
    if (inTopToc && trimmed === "") {
      continue;
    }
    inTopToc = false;
    cleanedLines.push(line);
  }

  return {
    title,
    description,
    body: cleanedLines.join("\n").trimStart(),
  };
}

function convertGitHubAlerts(markdown: string): string {
  const lines = markdown.split("\n");
  const out: string[] = [];
  let inCode = false;
  let i = 0;

  while (i < lines.length) {
    const line = lines[i];
    if (line.trim().startsWith("```")) {
      inCode = !inCode;
      out.push(line);
      i++;
      continue;
    }
    if (!inCode) {
      const alertMatch = line.match(/^>\s*\[!(NOTE|TIP|IMPORTANT|WARNING|CAUTION)\]\s*$/i);
      if (alertMatch) {
        const kind = GITHUB_ALERT_TO_STARLIGHT[alertMatch[1].toUpperCase()] ?? "note";
        out.push(`:::${kind}`);
        i++;
        while (i < lines.length && lines[i].startsWith(">")) {
          out.push(lines[i].replace(/^>\s?/, ""));
          i++;
        }
        out.push(":::");
        continue;
      }
    }
    out.push(line);
    i++;
  }

  return out.join("\n");
}

function rewriteRelativeLinks(markdown: string, currentRelPath: string): string {
  const currentDir = path.dirname(path.join(DOCS_DIR, currentRelPath));
  const lines = markdown.split("\n");
  let inCode = false;

  return lines
    .map((line) => {
      if (line.trim().startsWith("```")) {
        inCode = !inCode;
        return line;
      }
      if (inCode) return line;

      return line.replace(
        /(!?\[[^\]]+\])\(([^)]+)\)/g,
        (full, label: string, rawTarget: string) => {
          if (label.startsWith("!")) return full;
          const target = rawTarget.trim();
          if (
            target.startsWith("http://") ||
            target.startsWith("https://") ||
            target.startsWith("mailto:") ||
            target.startsWith("#")
          ) {
            return full;
          }

          const [filePart, anchor] = target.split("#", 2);
          const resolved = path.resolve(currentDir, filePart);
          const relFromDocs = path.relative(DOCS_DIR, resolved);

          if (!relFromDocs.startsWith("..") && !path.isAbsolute(relFromDocs)) {
            if (filePart.endsWith("/")) {
              const dirSlug = relFromDocs.split(path.sep).join("/").toLowerCase();
              return `${label}(${DOCS_BASE}/${dirSlug}/${anchor ? `#${anchor}` : ""})`;
            }
            if (relFromDocs.endsWith(".md")) {
              const slug = toStarlightId(relFromDocs);
              const route = slug === "index" ? `${DOCS_BASE}/` : `${DOCS_BASE}/${slug}/`;
              return `${label}(${route}${anchor ? `#${anchor}` : ""})`;
            }
          }

          // Links pointing outside docs/ (for example ../apps/web/README.md or ../CONTRIBUTING.md)
          // resolve cleanly to the repository on GitHub.
          const repoRoot = path.resolve(DOCS_DIR, "..");
          const relFromRepo = path.relative(repoRoot, resolved).split(path.sep).join("/");
          return `${label}(${REPO_URL}/blob/master/${relFromRepo}${anchor ? `#${anchor}` : ""})`;
        },
      );
    })
    .join("\n");
}

export function repoDocsLoader(): Loader {
  return {
    name: "repo-docs-loader",
    async load({ store, parseData, generateDigest, renderMarkdown, watcher }) {
      const loadAll = async () => {
        store.clear();
        const files = collectMarkdownFiles(DOCS_DIR);

        for (const relPath of files) {
          const absPath = path.join(DOCS_DIR, relPath);
          const raw = fs.readFileSync(absPath, "utf8");
          const id = toStarlightId(relPath);
          const fallbackTitle = path.basename(relPath, ".md").replaceAll("_", " ");
          const { title, description, body } = extractTitleAndBody(raw, fallbackTitle);

          const transformedBody = rewriteRelativeLinks(convertGitHubAlerts(body), relPath).replace(
            /^```env\b/gm,
            "```dotenv",
          );
          const posixRelPath = relPath.split(path.sep).join("/");

          const data = await parseData({
            id,
            data: {
              title,
              description: description || undefined,
              editUrl: `${REPO_URL}/edit/master/docs/${posixRelPath}`,
            },
          });

          const rendered = await renderMarkdown(transformedBody);

          store.set({
            id,
            data,
            body: transformedBody,
            // Starlight autogenerate matches paths relative to the docs collection root.
            filePath: posixRelPath,
            digest: generateDigest(raw),
            rendered,
          });
        }
      };

      await loadAll();

      if (watcher) {
        watcher.add(DOCS_DIR);
        watcher.on("change", (changedPath) => {
          if (changedPath.startsWith(DOCS_DIR)) {
            void loadAll();
          }
        });
      }
    },
  };
}
