#!/usr/bin/env python3
"""Verify built Hugo site under docs/public for baseURL, internal links, and non-empty pages."""
from html.parser import HTMLParser
from pathlib import Path
import sys
import urllib.parse


class LinkExtractor(HTMLParser):
    def __init__(self):
        super().__init__()
        self.refs = []

    def handle_starttag(self, tag, attrs):
        for k, v in attrs:
            if k in ("href", "src") and v:
                self.refs.append(v)


def main() -> int:
    repo_root = Path(__file__).resolve().parents[2]
    public_dir = repo_root / "docs" / "public"
    if not public_dir.is_dir():
        print(f"ERROR: {public_dir} does not exist. Run 'hugo --source docs --minify' first.", file=sys.stderr)
        return 1

    hugo_toml = (repo_root / "docs" / "hugo.toml").read_text(encoding="utf-8")
    base_url = ""
    for line in hugo_toml.splitlines():
        if line.strip().startswith("baseURL"):
            base_url = line.split("=", 1)[1].strip().strip('"').strip("'")
            break
    parsed_base = urllib.parse.urlparse(base_url)
    base_path = parsed_base.path.rstrip("/")

    html_files = sorted(public_dir.rglob("*.html"))
    if not html_files:
        print("ERROR: no HTML files generated in docs/public", file=sys.stderr)
        return 1

    errors = []
    for html_path in html_files:
        content = html_path.read_text(encoding="utf-8", errors="replace")
        parser = LinkExtractor()
        parser.feed(content)
        for ref in parser.refs:
            if ref.startswith(("http://", "https://", "mailto:", "data:", "#")):
                if ref.startswith(base_url) and base_path:
                    rel = urllib.parse.urlparse(ref).path[len(base_path):].lstrip("/")
                    target = public_dir / rel
                    if target.is_dir():
                        target = target / "index.html"
                    elif not target.exists() and (public_dir / rel / "index.html").exists():
                        target = public_dir / rel / "index.html"
                    if not target.exists():
                        errors.append(f"{html_path.relative_to(public_dir)}: broken absolute baseURL link {ref} -> {target}")
                continue
            clean_ref = ref.split("#", 1)[0].split("?", 1)[0]
            if not clean_ref:
                continue
            if clean_ref.startswith("/"):
                if base_path and clean_ref.startswith(base_path + "/"):
                    clean_ref = clean_ref[len(base_path) + 1:]
                elif base_path and clean_ref == base_path:
                    clean_ref = ""
                else:
                    clean_ref = clean_ref.lstrip("/")
                target = public_dir / clean_ref
            else:
                target = (html_path.parent / clean_ref).resolve()
            if target.is_dir():
                target = target / "index.html"
            elif not target.exists() and Path(str(target) + "/index.html").exists():
                target = Path(str(target) + "/index.html")
            if not target.exists():
                errors.append(f"{html_path.relative_to(public_dir)}: broken link {ref}")

    if errors:
        for e in errors[:20]:
            print(f"ERROR: {e}", file=sys.stderr)
        return 1

    print(f"Verified {len(html_files)} HTML pages in {public_dir} (basePath={base_path or '/'})")
    return 0


if __name__ == "__main__":
    sys.exit(main())
