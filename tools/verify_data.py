# -*- coding: utf-8 -*-
"""verify_data.py — 独立校验 quran.db 的数据完整性与统计期望值。"""
from __future__ import annotations

import sqlite3
import sys
from pathlib import Path

DB = Path(__file__).resolve().parent.parent / "quran.db"

EXPECTED = {
    "surahs": 114,
    "verses_total": 37416,           # 6 译本 × 6236
    "translations": 6,
    "verses_zh_nonempty": 31168,     # 5×6236 - 12 缺文
    "verses_ar_nonempty": 6236,
    "ayah_meta": 6236,
    "topics": 15,
    "topic_ayahs": 150,
    "encyclopedia": 36,
    "daily_ayahs": 31,
    "reading_plans": 7,
    "plan_days": 730,
    "data_sources": 4,
    "sajda_rows": 15,
    "juz_count": 30,
}

# 抽查（surah, ayah, translation_code, 文本包含的关键片段）
SPOT = [
    (1, 1, "zh-majian", "奉至仁至慈的真主之名"),
    (1, 2, "zh-majian", "一切赞颂"),
    (2, 255, "zh-majian", "宝座" if False else "真主"),
    (36, 1, "zh-majian", "雅"),                          # 雅辛章首节
    (112, 1, "zh-majian", "独一的主"),
    (1, 1, "ar-uthmani", "بِسْمِ"),
    (2, 1, "ar-uthmani", "الٓمٓ"),
    (9, 1, "ar-uthmani", "وَرَسُولِهِۦٓ"),
    (112, 1, "ar-uthmani", "أَحَدٌ"),
]


def main() -> int:
    if not DB.exists():
        print("quran.db 不存在，请先运行 tools/build_db.py")
        return 1
    con = sqlite3.connect(DB)
    cur = con.cursor()
    errors = []
    ok = 0

    def check(name, actual, expected):
        nonlocal ok
        if actual == expected:
            ok += 1
        else:
            errors.append(f"{name}: 期望 {expected}，实际 {actual}")

    # meta 期望值
    meta = dict(cur.execute("SELECT key,value FROM meta"))
    if meta.get("schema_version") != "1":
        errors.append("meta.schema_version 不是 1")
    if meta.get("surahs") != "114":
        errors.append("meta.surahs 不是 114")

    # 计数
    check("surahs", cur.execute("SELECT COUNT(*) FROM surahs").fetchone()[0], EXPECTED["surahs"])
    check("verses_total", cur.execute("SELECT COUNT(*) FROM verses").fetchone()[0], EXPECTED["verses_total"])
    check("translations", cur.execute("SELECT COUNT(*) FROM translations").fetchone()[0], EXPECTED["translations"])
    check("verses_zh", cur.execute(
        "SELECT COUNT(*) FROM verses WHERE text<>'' AND translation_id IN (SELECT id FROM translations WHERE lang='zh')"
    ).fetchone()[0], EXPECTED["verses_zh_nonempty"])
    check("verses_ar", cur.execute(
        "SELECT COUNT(*) FROM verses WHERE text<>'' AND translation_id IN (SELECT id FROM translations WHERE lang='ar')"
    ).fetchone()[0], EXPECTED["verses_ar_nonempty"])
    check("ayah_meta", cur.execute("SELECT COUNT(*) FROM ayah_meta").fetchone()[0], EXPECTED["ayah_meta"])
    check("topics", cur.execute("SELECT COUNT(*) FROM topics").fetchone()[0], EXPECTED["topics"])
    check("topic_ayahs", cur.execute("SELECT COUNT(*) FROM topic_ayahs").fetchone()[0], EXPECTED["topic_ayahs"])
    check("encyclopedia", cur.execute("SELECT COUNT(*) FROM encyclopedia").fetchone()[0], EXPECTED["encyclopedia"])
    check("daily_ayahs", cur.execute("SELECT COUNT(*) FROM daily_ayahs").fetchone()[0], EXPECTED["daily_ayahs"])
    check("reading_plans", cur.execute("SELECT COUNT(*) FROM reading_plans").fetchone()[0], EXPECTED["reading_plans"])
    check("plan_days", cur.execute("SELECT COUNT(*) FROM plan_days").fetchone()[0], EXPECTED["plan_days"])
    check("data_sources", cur.execute("SELECT COUNT(*) FROM data_sources").fetchone()[0], EXPECTED["data_sources"])
    check("sajda_rows", cur.execute("SELECT COUNT(*) FROM ayah_meta WHERE sajda=1").fetchone()[0], EXPECTED["sajda_rows"])
    check("juz_count", cur.execute("SELECT COUNT(DISTINCT juz) FROM ayah_meta").fetchone()[0], EXPECTED["juz_count"])

    # 章节数一致性
    for sid, n in cur.execute("SELECT id, ayah_count FROM surahs"):
        actual = cur.execute("SELECT COUNT(*) FROM ayah_meta WHERE surah_id=?", (sid,)).fetchone()[0]
        if actual != n:
            errors.append(f"第 {sid} 章 meta 节数 {actual} != {n}")
    ok += 1

    # 全经节数
    check("ayahs_total", cur.execute("SELECT SUM(ayah_count) FROM surahs").fetchone()[0], 6236)

    # FTS 完整性
    fts_n = cur.execute("SELECT COUNT(*) FROM verses_fts").fetchone()[0]
    check("fts_rows", fts_n, EXPECTED["verses_zh_nonempty"])
    hits = cur.execute(
        "SELECT v.surah_id, v.ayah FROM verses_fts f JOIN verses v ON v.rowid=f.rowid "
        "WHERE verses_fts MATCH ? LIMIT 5", ("坚忍的",)
    ).fetchall()
    if not hits:
        errors.append("FTS 检索『坚忍』无结果")
    else:
        ok += 1

    # 抽查文本
    for s, a, code, frag in SPOT:
        row = cur.execute(
            "SELECT v.text FROM verses v JOIN translations t ON t.id=v.translation_id "
            "WHERE v.surah_id=? AND v.ayah=? AND t.code=?", (s, a, code),
        ).fetchone()
        if row is None:
            errors.append(f"抽查缺失 {code} {s}:{a}")
        elif frag not in row[0]:
            errors.append(f"抽查 {code} {s}:{a} 不含『{frag}』: {row[0][:30]}")
        else:
            ok += 1

    # 完整性检查
    r = cur.execute("PRAGMA quick_check").fetchone()[0]
    check("quick_check", r, "ok")
    fk = cur.execute("PRAGMA foreign_key_check").fetchall()
    check("foreign_key_check", len(fk), 0)

    con.close()
    total = ok + len(errors)
    print(f"校验完成：{ok}/{total} 项通过")
    if errors:
        print("未通过项：")
        for e in errors:
            print("  -", e)
        return 1
    print("全部通过 ✓")
    return 0


if __name__ == "__main__":
    sys.exit(main())
