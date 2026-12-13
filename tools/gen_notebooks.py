#!/usr/bin/env python3
"""由各章 README、範例與練習題產生 Colab 筆記本（notebooks/*.ipynb）。

教材以各章資料夾為準，修改 README 或程式後重新執行即可同步：

    python3 tools/gen_notebooks.py
"""
import json
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
REPO = "ccwu0918/go-programming"
BLOB = f"https://github.com/{REPO}/blob/main"
GO_VERSION = "1.24.7"

# 需要特殊執行方式的範例（預設是 go run ./路徑）
RUN_OVERRIDES = {
    "ch02-input-output/examples/ohmcalc": 'echo "12 470" | go run ./ch02-input-output/examples/ohmcalc',
    "ch10-project-rlc/examples/analyzer": "go run ./ch10-project-rlc/examples/analyzer -r 10 -l 0.01 -c 1e-6 -csv sweep.csv",
    "ch11-concurrency/examples/adc": "go run -race ./ch11-concurrency/examples/adc",
}

SETUP = f'''# 安裝 Go 並下載教材（每次開啟筆記本先執行這一格）
import os, subprocess
GO_VERSION = "{GO_VERSION}"
if not os.path.exists("/usr/local/go/bin/go"):
    subprocess.run(f"wget -q https://go.dev/dl/go{{GO_VERSION}}.linux-amd64.tar.gz -O /tmp/go.tgz"
                   " && tar -C /usr/local -xzf /tmp/go.tgz", shell=True, check=True)
os.environ["PATH"] = "/usr/local/go/bin:" + os.environ["PATH"]
if not os.path.exists("/content/go-programming"):
    subprocess.run("git clone --depth 1 https://github.com/{REPO}.git /content/go-programming",
                   shell=True, check=True)
os.chdir("/content/go-programming")
print(subprocess.run(["go", "version"], capture_output=True, text=True).stdout)'''


def md(text):
    return {"cell_type": "markdown", "metadata": {}, "source": text.strip("\n").splitlines(keepends=True)}


def code(text):
    return {"cell_type": "code", "metadata": {}, "execution_count": None, "outputs": [],
            "source": text.strip("\n").splitlines(keepends=True)}


def absolutize(text, chapter):
    """把 README 裡的相對連結改成 GitHub 網址，Colab 裡才點得開。"""
    def repl(m):
        target = m.group(2)
        if re.match(r"^(https?:|#|mailto:)", target):
            return m.group(0)
        return f"{m.group(1)}({BLOB}/{chapter}/{target})"
    return re.sub(r"(\[[^\]]*\])\(([^)]+)\)", repl, text)


def split_sections(readme):
    """以 ## 標題切段，每段一個 markdown 格；練習段落另外處理。"""
    parts = re.split(r"(?m)^(?=## )", readme)
    return [p for p in parts if p.strip()]


def build(chapter_dir):
    chapter = chapter_dir.name
    nb_name = f"{chapter}.ipynb"
    readme = (chapter_dir / "README.md").read_text(encoding="utf-8")
    cells = [
        md(f'<a href="https://colab.research.google.com/github/{REPO}/blob/main/notebooks/{nb_name}" '
           'target="_parent"><img src="https://colab.research.google.com/assets/colab-badge.svg" '
           'alt="Open In Colab"/></a>'),
        md("# 班級:   學號:   姓名:  "),
        md("> 請先選「檔案 → 在雲端硬碟中儲存複本」，在自己的複本上作答。"),
        code(SETUP),
    ]

    sections = split_sections(absolutize(readme, chapter))
    exercise_md = ""
    for sec in sections:
        if sec.startswith("## 📝 練習"):
            exercise_md = sec
            continue
        cells.append(md(sec))

    examples = sorted((chapter_dir / "examples").glob("*/main.go"))
    if examples:
        cells.append(md("## ▶️ 動手執行範例\n\n每個範例分成兩格：第一格是程式碼（可以直接修改，"
                        "執行後會寫回檔案），第二格編譯並執行。"))
    for main_go in examples:
        rel_dir = main_go.parent.relative_to(ROOT).as_posix()
        src = main_go.read_text(encoding="utf-8")
        cells.append(md(f"### {main_go.parent.name}"))
        cells.append(code(f"%%writefile {rel_dir}/main.go\n{src}"))
        cells.append(code("!" + RUN_OVERRIDES.get(rel_dir, f"go run ./{rel_dir}")))

    ex_dir = chapter_dir / "exercises"
    if ex_dir.exists():
        cells.append(md(exercise_md or "## 📝 練習"))
        for f in ["types.go", "exercises.go"]:
            p = ex_dir / f
            if p.exists():
                note = "（題目定義，請勿修改，執行即可）" if f == "types.go" else "（在這裡作答）"
                cells.append(md(f"**{f}** {note}"))
                cells.append(code(f"%%writefile {chapter}/exercises/{f}\n{p.read_text(encoding='utf-8')}"))
        race = " -race" if chapter.startswith("ch11") else ""
        cells.append(md("執行測試，全部顯示 `ok` 就代表完成："))
        cells.append(code(f"!go test{race} -v ./{chapter}/exercises/ 2>&1 | tail -30"))

    nb = {
        "cells": cells,
        "metadata": {
            "colab": {"provenance": []},
            "kernelspec": {"display_name": "Python 3", "name": "python3"},
            "language_info": {"name": "python"},
        },
        "nbformat": 4,
        "nbformat_minor": 0,
    }
    out = ROOT / "notebooks" / nb_name
    out.parent.mkdir(exist_ok=True)
    out.write_text(json.dumps(nb, ensure_ascii=False, indent=1) + "\n", encoding="utf-8")
    return out


if __name__ == "__main__":
    for d in sorted(ROOT.glob("ch[0-9][0-9]-*")):
        print("產生", build(d).relative_to(ROOT))
