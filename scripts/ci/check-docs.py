#!/usr/bin/env python3
"""Verify internal Markdown links, docs/README.md coverage, and TOC presence."""

from __future__ import annotations

import os
import pathlib
import re
import sys

ROOT = pathlib.Path(__file__).resolve().parents[2]


def github_slugify(heading: str) -> str:
    """Match GitHub Flavored Markdown heading anchor generation."""
    text = heading.strip().lower()
    text = re.sub(r"[`*~]", "", text)
    # Remove punctuation except word chars (including _), spaces, and hyphens
    text = re.sub(r"[^\w\s-]", "", text)
    return text.replace(" ", "-")


def collect_headings(path: pathlib.Path) -> set[str]:
    slugs: set[str] = set()
    counts: dict[str, int] = {}
    in_code = False
    for line in path.read_text(encoding="utf-8").splitlines():
        if line.strip().startswith("```"):
            in_code = not in_code
            continue
        if in_code:
            continue
        match = re.match(r"^#{1,6}\s+(.+)$", line)
        if not match:
            continue
        slug = github_slugify(match.group(1))
        if slug in counts:
            counts[slug] += 1
            slug = f"{slug}-{counts[slug]}"
        else:
            counts[slug] = 0
        slugs.add(slug)
    return slugs


def main() -> int:
    os.chdir(ROOT)
    errors: list[str] = []

    top_docs = sorted(
        pathlib.Path("docs") / f
        for f in os.listdir("docs")
        if f.endswith(".md")
    )
    modpack_docs = sorted(
        pathlib.Path("docs/modpacks") / f
        for f in os.listdir("docs/modpacks")
        if f.endswith(".md")
    )
    checked_files = [
        pathlib.Path("README.md"),
        pathlib.Path("CONTRIBUTING.md"),
        *top_docs,
        *modpack_docs,
    ]
    checked_files = [p for p in checked_files if p.exists()]

    headings_cache: dict[pathlib.Path, set[str]] = {}

    def get_headings(target: pathlib.Path) -> set[str]:
        if target not in headings_cache:
            headings_cache[target] = collect_headings(target)
        return headings_cache[target]

    for doc in checked_files:
        lines = doc.read_text(encoding="utf-8").splitlines()
        in_code = False
        h2_count = 0
        for idx, line in enumerate(lines, 1):
            if line.strip().startswith("```"):
                in_code = not in_code
                continue
            if in_code:
                continue
            if line.startswith("## "):
                h2_count += 1
            for match in re.finditer(r"\[([^\]]+)\]\(([^)]+)\)", line):
                raw_target = match.group(2).split()[0]
                if raw_target.startswith(("http://", "https://", "mailto:")):
                    continue
                file_part, *anchor_parts = raw_target.split("#", 1)
                anchor = anchor_parts[0] if anchor_parts else None
                resolved = (
                    pathlib.Path(os.path.normpath(doc.parent / file_part))
                    if file_part
                    else doc
                )
                if not resolved.exists():
                    errors.append(f"{doc}:{idx}: broken link to {raw_target}")
                elif anchor and resolved.is_file() and resolved.suffix == ".md":
                    if anchor not in get_headings(resolved):
                        errors.append(
                            f"{doc}:{idx}: missing anchor #{anchor} in {resolved}"
                        )

        if doc in [pathlib.Path("README.md"), *top_docs] and h2_count >= 4:
            has_toc = any(re.match(r"^- \[.*\]\(#", l) for l in lines[:45])
            if not has_toc:
                errors.append(f"{doc}: has {h2_count} H2 sections but no top TOC")

    docs_readme = pathlib.Path("docs/README.md").read_text(encoding="utf-8")
    for doc in top_docs:
        if doc.name == "README.md":
            continue
        if doc.name not in docs_readme:
            errors.append(f"docs/README.md: missing link to {doc.name}")

    modpacks_catalog = pathlib.Path("docs/MODPACKS.md").read_text(encoding="utf-8")
    for mp in modpack_docs:
        rel = f"modpacks/{mp.name}"
        if rel not in docs_readme:
            errors.append(f"docs/README.md: missing modpack guide {rel}")
        if rel not in modpacks_catalog:
            errors.append(f"docs/MODPACKS.md: missing modpack guide {rel}")

    if errors:
        for err in errors:
            print(f"ERROR: {err}", file=sys.stderr)
        return 1

    print(
        f"docs check passed ({len(checked_files)} files, {len(modpack_docs)} modpacks verified)"
    )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
