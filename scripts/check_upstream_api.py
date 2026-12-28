#!/usr/bin/env python3
"""Detect drift between this SDK's endpoint catalog and the upstream REST docs."""

import argparse
import base64
import json
import os
import re
import sys
import time
import urllib.error
import urllib.request

REPO = os.path.normpath(os.path.join(os.path.dirname(os.path.abspath(__file__)), ".."))
UPSTREAM = {
    "owner": "Hithink-Tech-Org",
    "repo": "Financial-API",
    "ref": "main",
    "docs_dir": "docs/api",
}
GROUPS = ["meta", "a-share", "hk-share", "index", "fund", "futures", "options", "news"]
DUMPS_FILE = "market-dumps.md"
PUBLIC_SCOPE = "公开"
INTERNAL_SCOPE = "端内"
END_INDEX_FILE = "README.md"
FETCH_ATTEMPTS = 4
FETCH_RETRY_STATUS = {403, 429, 500, 502, 503, 504}
FETCH_BACKOFF_SECONDS = 2.0

TABLE_ROW = re.compile(
    r"^\|\s*\[(?P<title>.+?)\]\((?P<doc>[^)\s]+)\)\s*"
    r"\|\s*`?(?P<method>GET|POST|PUT|DELETE|PATCH)\s+(?P<path>/[^\s`|]+)`?\s*"
    r"\|\s*(?P<scope>[^|]*?)\s*\|$"
)
PATH_BLOCK = re.compile(r"^\s{0,3}GET\s+(/\S+)\s*$", re.MULTILINE)
CATALOG_ROW = re.compile(
    r'\{Name:\s*"(?P<name>[^"]*)",\s*Group:\s*"(?P<group>[^"]*)",\s*'
    r'Method:\s*"(?P<method>[^"]*)",\s*Path:\s*"(?P<path>[^"]*)",\s*'
    r'Access:\s*"(?P<access>[^"]*)",\s*Doc:\s*"(?P<doc>[^"]*)"\}'
)


class UpstreamFetchError(RuntimeError):
    pass


def github_headers():
    headers = {
        "User-Agent": "hithink-finance-go-api-drift-check",
        "Accept": "application/vnd.github+json",
    }
    token = os.environ.get("GITHUB_TOKEN") or os.environ.get("GH_TOKEN")
    if token:
        headers["Authorization"] = f"Bearer {token}"
    return headers


def fetch_with_retry(url, decode):
    last_error = None
    for attempt in range(FETCH_ATTEMPTS):
        req = urllib.request.Request(url, headers=github_headers())
        try:
            with urllib.request.urlopen(req, timeout=30) as resp:
                return decode(resp.read())
        except urllib.error.HTTPError as err:
            last_error = err
            if err.code not in FETCH_RETRY_STATUS:
                break
        except (urllib.error.URLError, TimeoutError, OSError) as err:
            last_error = err
        if attempt < FETCH_ATTEMPTS - 1:
            time.sleep(FETCH_BACKOFF_SECONDS * (2 ** attempt))
    raise UpstreamFetchError(f"{url} -> {last_error}")


def fetch_text(url):
    def decode(payload):
        return payload.decode("utf-8", "replace")

    return fetch_with_retry(url, decode)


def raw_doc_url(path):
    return (
        f"https://raw.githubusercontent.com/{UPSTREAM['owner']}/{UPSTREAM['repo']}/"
        f"{UPSTREAM['ref']}/{UPSTREAM['docs_dir']}/{path}"
    )


def doc_tree():
    url = (
        f"https://api.github.com/repos/{UPSTREAM['owner']}/{UPSTREAM['repo']}/git/trees/"
        f"{UPSTREAM['ref']}?recursive=1"
    )

    def decode(payload):
        data = json.loads(payload.decode("utf-8", "replace"))
        if data.get("truncated"):
            raise UpstreamFetchError("上游文档目录树被截断，无法完整校验")
        prefix = f"{UPSTREAM['docs_dir']}/"
        return {
            item["path"][len(prefix) :]: item["sha"]
            for item in data.get("tree", [])
            if item.get("type") == "blob" and item["path"].startswith(prefix)
        }

    return fetch_with_retry(url, decode)


def fetch_blobs(tree, paths):
    loaded = {}
    for path in paths:
        blob_sha = tree.get(path)
        if not blob_sha:
            continue
        url = (
            f"https://api.github.com/repos/{UPSTREAM['owner']}/{UPSTREAM['repo']}/git/blobs/{blob_sha}"
        )

        def decode(payload):
            data = json.loads(payload.decode("utf-8", "replace"))
            return base64.b64decode(data["content"]).decode("utf-8", "replace")

        loaded[path] = fetch_with_retry(url, decode)
    return loaded


def fetch_indexes(paths):
    """Fetch index pages from the raw CDN, falling back to the git tree for the rest."""
    texts = {}
    errors = {}
    pending = []
    for path in paths:
        try:
            texts[path] = fetch_text(raw_doc_url(path))
        except UpstreamFetchError as err:
            errors[path] = [str(err)]
            pending.append(path)

    if not pending:
        return texts, errors

    try:
        tree = doc_tree()
        loaded = fetch_blobs(tree, pending)
    except (UpstreamFetchError, ValueError, KeyError, TypeError) as err:
        for path in pending:
            errors[path].append(str(err))
        return texts, errors

    for path in pending:
        if path in loaded:
            texts[path] = loaded[path]
        else:
            errors[path].append("上游 docs/api 目录树中不存在该文件")
    return texts, errors


def parse_rows(text, source):
    rows = []
    for line in text.splitlines():
        m = TABLE_ROW.match(line.strip())
        if not m:
            continue
        rows.append(
            {
                "title": m.group("title").strip(),
                "doc": m.group("doc").strip(),
                "method": m.group("method").strip(),
                "path": m.group("path").strip(),
                "scope": m.group("scope").strip(),
                "source": source,
            }
        )
    return rows


def parse_dumps(text):
    rows = []
    for block in text.split("\n## "):
        title_line = block.splitlines()[0].strip() if block.strip() else ""
        m = PATH_BLOCK.search(block)
        if not m:
            continue
        rows.append(
            {
                "title": re.sub(r"^\d+\.\s*", "", title_line),
                "doc": DUMPS_FILE,
                "method": "GET",
                "path": m.group(1).strip(),
                "scope": PUBLIC_SCOPE,
                "source": DUMPS_FILE,
            }
        )
    return rows


def index_paths():
    return [END_INDEX_FILE] + [f"{group}/{END_INDEX_FILE}" for group in GROUPS] + [DUMPS_FILE]


def load_upstream():
    paths = index_paths()
    texts, errors = fetch_indexes(paths)
    for path in paths:
        if path not in texts:
            raise UpstreamFetchError(f"无法读取上游文档 {path}: {'; '.join(errors[path])}")

    rows = []
    for path in paths:
        if path == DUMPS_FILE:
            rows.extend(parse_dumps(texts[path]))
        else:
            rows.extend(parse_rows(texts[path], path))

    merged = {}
    for row in rows:
        entry = merged.setdefault(
            (row["method"], row["path"]),
            {
                "title": row["title"],
                "doc": row["doc"],
                "method": row["method"],
                "path": row["path"],
                "scopes": set(),
                "sources": set(),
            },
        )
        entry["scopes"].add(row["scope"] or "未知")
        entry["sources"].add(row["source"])
        if len(row["title"]) > len(entry["title"]):
            entry["title"] = row["title"]
    return merged


def load_local():
    catalog_path = os.path.join(REPO, "endpoints.go")
    with open(catalog_path, encoding="utf-8") as fh:
        text = fh.read()
    entries = [m.groupdict() for m in CATALOG_ROW.finditer(text)]
    if not entries:
        raise RuntimeError("未能在 endpoints.go 中解析出 endpointCatalog，请检查文件结构是否变更")
    return {(entry["method"], entry["path"]): entry for entry in entries}


def load_exclusions():
    path = os.path.join(REPO, "docs", "EXCLUSIONS.md")
    paths = set()
    if not os.path.exists(path):
        return paths
    with open(path, encoding="utf-8") as fh:
        for line in fh:
            for p in re.findall(r"`(/(?:api|dump)/[^`]+)`", line):
                paths.add(p.rstrip("/"))
    return paths


def normalize_doc(doc):
    doc = doc.strip()
    while doc.startswith("../"):
        doc = doc[3:]
    if doc.startswith("./"):
        doc = doc[2:]
    return doc


def doc_anchor(doc):
    base, _, anchor = normalize_doc(doc).partition("#")
    return base.rsplit("/", 1)[-1], anchor


def doc_matches(local_doc, upstream_doc):
    return doc_anchor(local_doc) == doc_anchor(upstream_doc)


def doc_to_url(doc):
    return (
        f"https://github.com/{UPSTREAM['owner']}/{UPSTREAM['repo']}/blob/"
        f"{UPSTREAM['ref']}/{UPSTREAM['docs_dir']}/{normalize_doc(doc)}"
    )


def doc_candidates(filename):
    return [f"{group}/{filename}" for group in GROUPS] + [filename]


def classify_scopes(scopes):
    has_public = any(s.startswith(PUBLIC_SCOPE) for s in scopes)
    has_internal = any(s.startswith(INTERNAL_SCOPE) for s in scopes)
    return has_public, has_internal


def check():
    upstream = load_upstream()
    local = load_local()
    excluded = load_exclusions()

    try:
        tree = doc_tree()
        tree_error = ""
    except (UpstreamFetchError, ValueError, KeyError) as err:
        tree = None
        tree_error = str(err)

    missing = []
    unexpected = []
    scope_mismatch = []
    doc_mismatch = []
    missing_doc_files = []

    index_pages = {DUMPS_FILE} | {f"{group}/{END_INDEX_FILE}" for group in GROUPS}
    reported_pages = set()
    for entry in upstream.values():
        filename = doc_anchor(entry["doc"])[0]
        if tree is None or filename in index_pages or filename in reported_pages:
            continue
        reported_pages.add(filename)
        if not any(candidate in tree for candidate in doc_candidates(filename)):
            missing_doc_files.append(
                {**entry, "error": "上游 docs/api 目录树中找不到对应文档页"}
            )

    for key, entry in upstream.items():
        has_public, _ = classify_scopes(entry["scopes"])
        if key in local:
            if not has_public:
                scope_mismatch.append(entry)
            continue
        if entry["path"] in excluded or not has_public:
            continue
        missing.append(entry)

    for key, entry in local.items():
        if key not in upstream and entry["path"] not in excluded and entry["access"] == "public":
            unexpected.append(entry)
        upstream_entry = upstream.get(key)
        if upstream_entry is None:
            continue
        if not doc_matches(entry["doc"], upstream_entry["doc"]):
            doc_mismatch.append(
                {
                    "path": entry["path"],
                    "local_doc": entry["doc"],
                    "upstream_doc": upstream_entry["doc"],
                }
            )

    public_count = sum(1 for e in upstream.values() if classify_scopes(e["scopes"])[0])
    internal_count = sum(
        1
        for e in upstream.values()
        if not classify_scopes(e["scopes"])[0] and classify_scopes(e["scopes"])[1]
    )

    return {
        "upstream_public": public_count,
        "upstream_internal": internal_count,
        "local": len(local),
        "excluded": len(excluded),
        "tree_warning": tree_error,
        "missing": missing,
        "unexpected": unexpected,
        "scope_mismatch": scope_mismatch,
        "doc_mismatch": doc_mismatch,
        "missing_doc_files": missing_doc_files,
    }


PROBLEM_KEYS = ("missing", "unexpected", "scope_mismatch", "doc_mismatch", "missing_doc_files")


def problem_count(result):
    return sum(len(result[key]) for key in PROBLEM_KEYS)


def render(result):
    lines = [
        "## 上游 API 文档漂移检查",
        "",
        (
            f"上游公开端点（含 Market Dumps）：{result['upstream_public']}，"
            f"端内专用：{result['upstream_internal']}，"
            f"已豁免：{result['excluded']}，本仓库端点：{result['local']}"
        ),
        "",
    ]
    if result["tree_warning"]:
        lines.append(f"> 未能加载上游文档目录树，已跳过「文档页是否存在」检查：{result['tree_warning']}")
        lines.append("")

    if result["missing"]:
        lines.append(f"### 上游有、本仓库缺失（{len(result['missing'])}）")
        lines.append("")
        lines.append("| 接口 | 路径 | 上游文档 | 索引来源 |")
        lines.append("| --- | --- | --- | --- |")
        for e in result["missing"]:
            lines.append(
                f"| {e['title']} | `{e['method']} {e['path']}` | "
                f"[{e['doc']}]({doc_to_url(e['doc'])}) | {', '.join(sorted(e['sources']))} |"
            )
        lines.append("")

    if result["unexpected"]:
        lines.append(f"### 本仓库有、上游已移除或不再公开（{len(result['unexpected'])}）")
        lines.append("")
        lines.append("| 方法 | 路径 | Go 名称 / 分组 |")
        lines.append("| --- | --- | --- |")
        for e in result["unexpected"]:
            lines.append(f"| {e['method']} | `{e['path']}` | {e['name']} / {e['group']} |")
        lines.append("")

    if result["scope_mismatch"]:
        lines.append(f"### 上游已标记非公开但本仓库仍以 public 封装（{len(result['scope_mismatch'])}）")
        lines.append("")
        lines.append("| 路径 | 上游使用范围 |")
        lines.append("| --- | --- |")
        for e in result["scope_mismatch"]:
            lines.append(f"| `{e['method']} {e['path']}` | {', '.join(sorted(e['scopes']))} |")
        lines.append("")

    if result["doc_mismatch"]:
        lines.append(f"### 文档锚点不一致（{len(result['doc_mismatch'])}）")
        lines.append("")
        lines.append("| 路径 | 本仓库 Doc | 上游 Doc |")
        lines.append("| --- | --- | --- |")
        for e in result["doc_mismatch"]:
            lines.append(f"| `{e['path']}` | `{e['local_doc']}` | `{e['upstream_doc']}` |")
        lines.append("")

    if result["missing_doc_files"]:
        lines.append(f"### 上游索引引用的文档页不存在（{len(result['missing_doc_files'])}）")
        lines.append("")
        for e in result["missing_doc_files"]:
            lines.append(f"- `{e['doc']}` 来自 `{e['method']} {e['path']}`：{e['error']}")
        lines.append("")

    if problem_count(result) == 0:
        lines.append("本仓库端点目录与上游公开文档一致。")
    else:
        lines.append(
            f"发现 {problem_count(result)} 处漂移，请同步 [endpoints.go](endpoints.go)、"
            "[services.go](services.go) 与 [docs/API_REFERENCE.md](docs/API_REFERENCE.md)。"
        )
    lines.append("")
    return "\n".join(lines)


def main():
    parser = argparse.ArgumentParser(description="检查上游 REST 文档与本地端点目录是否一致")
    parser.add_argument("--json", action="store_true", help="以 JSON 输出检查结果")
    parser.add_argument("--step-summary", help="将 Markdown 报告写入指定文件（GitHub Actions summary）")
    parser.add_argument(
        "--allow-fetch-failure",
        action="store_true",
        help="上游网络不可达时只告警不失败，避免临时网络问题造成每日误报",
    )
    args = parser.parse_args()

    try:
        result = check()
    except (UpstreamFetchError, RuntimeError, urllib.error.URLError, TimeoutError, OSError) as err:
        message = f"无法获取上游文档：{err}"
        if args.allow_fetch_failure:
            print(f"::warning::{message}")
            return 0
        print(f"::error::{message}")
        return 2

    report = render(result)
    if args.json:
        payload = {k: v for k, v in result.items() if k != "tree_warning"}
        print(json.dumps(payload, ensure_ascii=False, indent=2))
    else:
        print(report)

    if args.step_summary:
        with open(args.step_summary, "w", encoding="utf-8") as fh:
            fh.write(report)

    problems = problem_count(result)
    if problems:
        print(f"::error::上游 API 文档与本地端点目录存在 {problems} 处漂移")
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
