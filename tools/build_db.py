# -*- coding: utf-8 -*-
"""build_db.py — 从 data_sources/ 构建 F:/古兰经/quran.db

数据源：
  raw/malekverse_dataset.json        阿文乌斯曼体全文 + juz/hizb/manzil/ruku/叩头标记（Hafs，6236 节）
  raw/chapters.json                  114 章元数据（章名阿文/拉丁转写/英译、麦加麦地那、节数）—— risan/quran-json
  raw/simple_quran.json（可选）      阿文易姆拉体（risan/quran-json，Tanzil）
  raw/zh_*.json                      五个中文译本（马坚/马金鹏/王静斋/仝道章/马仲刚）—— salaamalykum/quran-semantic-search
  curated/surahs_zh.json             114 章中文名与导读（自编）
  curated/topics_zh.json             15 主题 150 节主题经文（自编）
  curated/encyclopedia_zh.json       36 条百科词条（自编）
  curated/daily_zh.json              31 条每日金句（自编）
  curated/plans_custom_zh.json       3 套自编计划；另有 4 套按节自动切分的通读计划
"""
from __future__ import annotations

import json
import re
import sqlite3
import sys
from collections import Counter
from datetime import date
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
RAW = ROOT / "data_sources" / "raw"
CURATED = ROOT / "data_sources" / "curated"
DB_PATH = ROOT / "quran.db"

TOTAL_AYAHS = 6236
SURAH_COUNT = 114
TONES = ["gold", "rose", "sage", "sky", "violet"]

BASMALA = "بِسْمِ ٱللَّهِ ٱلرَّحْمَٰنِ ٱلرَّحِيمِ"

# 中文译本元信息（code 顺序即默认排序）
ZH_TRANSLATIONS = [
    {"code": "zh-majian", "name": "古兰经（马坚译本）", "short_name": "马坚",
     "year": 1981, "file": "zh_majian.json", "note": "马坚教授译本，通行社科社版；译文据 salaamalykum/quran-semantic-search 整理"},
    {"code": "zh-mazhonggang", "name": "古兰经（马仲刚译本）", "short_name": "马仲刚",
     "year": 2005, "file": "zh_mazhonggang.json", "note": "现代白话风格译本"},
    {"code": "zh-wangjingzhai", "name": "古兰经（王静斋译本 · 丙种）", "short_name": "王静斋",
     "year": 1946, "file": "zh_wangjingzhai.json", "note": "民国白话译本"},
    {"code": "zh-tongdaozhang", "name": "古兰经（仝道章译本）", "short_name": "仝道章",
     "year": 1989, "file": "zh_tongdaozhang.json", "note": "直译风格译本；24:7 上游缺文"},
    {"code": "zh-majinpeng", "name": "古兰经（马金鹏译本）", "short_name": "马金鹏",
     "year": 2013, "file": "zh_majinpeng.json", "note": "注释风格译本；上游 11 节缺文（53:14 等）"},
]

AR_TRANSLATIONS = [
    {"code": "ar-uthmani", "name": "古兰经（阿拉伯文 · 乌斯曼体）", "short_name": "乌斯曼体",
     "year": 2021, "note": "哈夫斯传诵，Tanzil 校本"},
    {"code": "ar-simple", "name": "古兰经（阿拉伯文 · 易姆拉体）", "short_name": "易姆拉体",
     "year": 2021, "note": "现代书写体，便于检索比对"},
]

TANZIL_NOTICE = ("Tanzil Quran Text. Copyright (C) 2007-2021 Tanzil Project. "
                 "License: Creative Commons Attribution 3.0. Verbatim copies only; "
                 "changing it is not allowed. Source: https://tanzil.net")


def load_json(path: Path):
    with open(path, "r", encoding="utf-8") as f:
        return json.load(f)


def create_schema(con: sqlite3.Connection) -> None:
    con.executescript(
        """
        PRAGMA page_size = 4096;
        PRAGMA auto_vacuum = NONE;
        PRAGMA journal_mode = DELETE;
        PRAGMA synchronous = OFF;
        PRAGMA temp_store = MEMORY;

        CREATE TABLE meta (
            key   TEXT PRIMARY KEY,
            value TEXT NOT NULL
        ) WITHOUT ROWID;

        CREATE TABLE translations (
            id          INTEGER PRIMARY KEY,
            code        TEXT NOT NULL UNIQUE,
            name        TEXT NOT NULL,
            short_name  TEXT NOT NULL,
            language    TEXT NOT NULL,
            lang        TEXT NOT NULL,
            direction   TEXT NOT NULL DEFAULT 'ltr',
            year        INTEGER,
            license     TEXT NOT NULL,
            license_note TEXT NOT NULL DEFAULT '',
            source      TEXT NOT NULL DEFAULT '',
            source_url  TEXT NOT NULL DEFAULT '',
            attribution TEXT,
            sort_order  INTEGER NOT NULL DEFAULT 0
        );

        CREATE TABLE surahs (
            id            INTEGER PRIMARY KEY,          -- 1..114
            name_ar       TEXT NOT NULL,
            name_roman    TEXT NOT NULL,
            name_en       TEXT NOT NULL,
            name_zh       TEXT NOT NULL,
            revelation    TEXT NOT NULL CHECK (revelation IN ('meccan','medinan')),
            ayah_count    INTEGER NOT NULL,
            word_count    INTEGER NOT NULL DEFAULT 0,
            intro         TEXT NOT NULL DEFAULT '',
            key_ayah_ref  TEXT NOT NULL DEFAULT '',
            key_ayah_text TEXT NOT NULL DEFAULT '',
            start_juz     INTEGER NOT NULL DEFAULT 1,
            end_juz       INTEGER NOT NULL DEFAULT 1
        );
        CREATE INDEX idx_surahs_revelation ON surahs(revelation, id);

        CREATE TABLE verses (
            id             INTEGER PRIMARY KEY,
            translation_id INTEGER NOT NULL REFERENCES translations(id),
            surah_id       INTEGER NOT NULL REFERENCES surahs(id),
            ayah           INTEGER NOT NULL,
            text           TEXT NOT NULL DEFAULT ''
        );
        CREATE UNIQUE INDEX idx_verses_ref ON verses(translation_id, surah_id, ayah);
        CREATE INDEX idx_verses_surah ON verses(surah_id, ayah);

        -- 无内容 FTS5（trigram 分词）：仅索引 5 个中文译本，阿文原文不做全文索引
        CREATE VIRTUAL TABLE verses_fts USING fts5(
            text,
            tokenize = 'trigram',
            content = ''
        );

        CREATE TABLE ayah_meta (
            surah_id  INTEGER NOT NULL,
            ayah      INTEGER NOT NULL,
            global_id INTEGER NOT NULL UNIQUE,
            juz       INTEGER NOT NULL,
            hizb      INTEGER NOT NULL,
            manzil    INTEGER NOT NULL,
            ruku      INTEGER NOT NULL,
            sajda     INTEGER NOT NULL DEFAULT 0,
            PRIMARY KEY (surah_id, ayah)
        ) WITHOUT ROWID;
        CREATE INDEX idx_ayah_meta_juz ON ayah_meta(juz, global_id);

        CREATE TABLE encyclopedia (
            id         INTEGER PRIMARY KEY,
            slug       TEXT NOT NULL UNIQUE,
            name       TEXT NOT NULL,
            name_en    TEXT NOT NULL DEFAULT '',
            category   TEXT NOT NULL,
            summary    TEXT NOT NULL,
            sort_order INTEGER NOT NULL DEFAULT 0
        );
        CREATE INDEX idx_encyclopedia_cat  ON encyclopedia(category, sort_order);

        CREATE TABLE topics (
            id          INTEGER PRIMARY KEY,
            slug        TEXT NOT NULL UNIQUE,
            name        TEXT NOT NULL,
            name_en     TEXT NOT NULL DEFAULT '',
            description TEXT NOT NULL,
            tone        TEXT NOT NULL DEFAULT 'gold',
            sort_order  INTEGER NOT NULL DEFAULT 0
        );

        CREATE TABLE topic_ayahs (
            topic_id INTEGER NOT NULL REFERENCES topics(id) ON DELETE CASCADE,
            position INTEGER NOT NULL,
            surah_id INTEGER NOT NULL,
            ayah     INTEGER NOT NULL,
            ref      TEXT NOT NULL,
            PRIMARY KEY (topic_id, position)
        ) WITHOUT ROWID;

        CREATE TABLE daily_ayahs (
            id        INTEGER PRIMARY KEY,
            ref       TEXT NOT NULL,
            surah_id  INTEGER NOT NULL,
            ayah_start INTEGER NOT NULL,
            ayah_end  INTEGER NOT NULL DEFAULT 0,
            note      TEXT NOT NULL DEFAULT ''
        );

        CREATE TABLE reading_plans (
            id          TEXT PRIMARY KEY,
            title       TEXT NOT NULL,
            subtitle    TEXT NOT NULL,
            description TEXT NOT NULL,
            days        INTEGER NOT NULL,
            tag         TEXT NOT NULL DEFAULT '',
            tone        TEXT NOT NULL DEFAULT 'gold',
            sort_order  INTEGER NOT NULL DEFAULT 0
        ) WITHOUT ROWID;

        CREATE TABLE plan_days (
            plan_id  TEXT NOT NULL REFERENCES reading_plans(id) ON DELETE CASCADE,
            day      INTEGER NOT NULL,
            title    TEXT NOT NULL,
            readings TEXT NOT NULL,   -- JSON: [[surah_id, ayah_start, ayah_end], ...]
            PRIMARY KEY (plan_id, day)
        ) WITHOUT ROWID;

        -- ===== 用户数据 =====
        CREATE TABLE user_plans (
            plan_id    TEXT PRIMARY KEY REFERENCES reading_plans(id) ON DELETE CASCADE,
            start_date TEXT NOT NULL,
            created_at TEXT NOT NULL
        ) WITHOUT ROWID;

        CREATE TABLE plan_progress (
            plan_id      TEXT NOT NULL,
            day          INTEGER NOT NULL,
            completed_at TEXT NOT NULL,
            PRIMARY KEY (plan_id, day)
        ) WITHOUT ROWID;

        CREATE TABLE bookmarks (
            surah_id        INTEGER NOT NULL,
            ayah            INTEGER NOT NULL,
            translation_code TEXT NOT NULL DEFAULT 'zh-majian',
            created_at      TEXT NOT NULL,
            PRIMARY KEY (surah_id, ayah)
        ) WITHOUT ROWID;

        CREATE TABLE highlights (
            surah_id        INTEGER NOT NULL,
            ayah            INTEGER NOT NULL,
            color           TEXT NOT NULL,
            translation_code TEXT NOT NULL DEFAULT 'zh-majian',
            updated_at      TEXT NOT NULL,
            PRIMARY KEY (surah_id, ayah)
        ) WITHOUT ROWID;

        CREATE TABLE notes (
            id              INTEGER PRIMARY KEY AUTOINCREMENT,
            surah_id        INTEGER NOT NULL,
            ayah            INTEGER NOT NULL,
            translation_code TEXT NOT NULL DEFAULT 'zh-majian',
            content         TEXT NOT NULL,
            created_at      TEXT NOT NULL,
            updated_at      TEXT NOT NULL,
            UNIQUE (surah_id, ayah)
        );

        CREATE TABLE reading_progress (
            surah_id        INTEGER NOT NULL,
            translation_code TEXT NOT NULL DEFAULT 'zh-majian',
            first_read_at   TEXT NOT NULL,
            last_read_at    TEXT NOT NULL,
            read_count      INTEGER NOT NULL DEFAULT 1,
            PRIMARY KEY (surah_id)
        ) WITHOUT ROWID;
        CREATE INDEX idx_reading_progress_last ON reading_progress(last_read_at DESC);

        CREATE TABLE reading_activity (
            day     TEXT PRIMARY KEY,   -- YYYY-MM-DD
            ayahs   INTEGER NOT NULL DEFAULT 0,
            last_at TEXT NOT NULL
        ) WITHOUT ROWID;

        CREATE TABLE search_history (
            id         INTEGER PRIMARY KEY AUTOINCREMENT,
            query      TEXT NOT NULL,
            scope      TEXT NOT NULL DEFAULT 'zh-majian',
            results    INTEGER NOT NULL DEFAULT 0,
            took_ms    REAL NOT NULL DEFAULT 0,
            created_at TEXT NOT NULL
        );
        CREATE INDEX idx_search_history_created ON search_history(created_at DESC);

        CREATE TABLE settings (
            key   TEXT PRIMARY KEY,
            value TEXT NOT NULL
        ) WITHOUT ROWID;

        CREATE TABLE data_sources (
            id      INTEGER PRIMARY KEY,
            name    TEXT NOT NULL,
            url     TEXT NOT NULL,
            license TEXT NOT NULL,
            usage   TEXT NOT NULL,
            note    TEXT NOT NULL DEFAULT ''
        );
        """
    )


def main() -> int:
    chapters = load_json(RAW / "chapters.json")
    mv = load_json(RAW / "malekverse_dataset.json")
    surahs_cur = load_json(CURATED / "surahs_zh.json")
    topics_cur = load_json(CURATED / "topics_zh.json")
    encyc_cur = load_json(CURATED / "encyclopedia_zh.json")
    daily_cur = load_json(CURATED / "daily_zh.json")
    plans_cur = load_json(CURATED / "plans_custom_zh.json")

    # ---------- 校验原始数据 ----------
    assert len(chapters) == SURAH_COUNT, "章数不是 114"
    assert sum(c["total_verses"] for c in chapters) == TOTAL_AYAHS, "chapters 节数合计不是 6236"
    assert len(mv) == TOTAL_AYAHS, "malekverse 记录数不是 6236"

    ayah_count_by_surah = Counter()
    for r in mv:
        ayah_count_by_surah[r["surah_no"]] += 1
    for c in chapters:
        s = c["id"]
        assert ayah_count_by_surah[s] == c["total_verses"], f"第 {s} 章节数不一致"
    assert sum(ayah_count_by_surah.values()) == TOTAL_AYAHS

    zh_data = {}
    for spec in ZH_TRANSLATIONS:
        rows = load_json(RAW / spec["file"])
        assert len(rows) == TOTAL_AYAHS, f"{spec['code']} 记录数不是 6236"
        text = {}
        empty = []
        for r in rows:
            key = (int(r["sura"]), int(r["aya"]))
            t = (r.get("text") or "").strip()
            text[key] = t
            if not t:
                empty.append(key)
        assert len(text) == TOTAL_AYAHS, f"{spec['code']} 有重复章节键"
        zh_data[spec["code"]] = text
        if empty:
            print(f"  [警告] {spec['code']} 缺 {len(empty)} 节: {empty[:6]}")

    # 可选：阿文易姆拉体（risan）
    simple_texts = None
    simple_path = RAW / "simple_quran.json"
    if simple_path.exists():
        try:
            simple = load_json(simple_path)
            if isinstance(simple, dict):
                simple = [simple]
            simple_texts = {}
            ok = True
            for ch in simple:
                sid = int(ch["id"])
                for v in ch.get("verses", []):
                    simple_texts[(sid, int(v["id"]))] = (v.get("text") or "").strip()
            if len(simple_texts) != TOTAL_AYAHS:
                ok = False
            if ok:
                print(f"  阿文易姆拉体：{len(simple_texts)} 节")
            else:
                simple_texts = None
        except Exception as e:  # noqa: BLE001
            print(f"  [警告] simple_quran.json 解析失败：{e}")
            simple_texts = None
    if simple_texts is None:
        print("  [提示] 未启用易姆拉体（文件缺失或数据不完整），仅收录乌斯曼体")

    # 章导读映射
    cur_by_id = {int(c["id"]): c for c in surahs_cur}
    assert set(cur_by_id) == set(range(1, SURAH_COUNT + 1)), "章导读 id 不完整"

    # ---------- 建库 ----------
    if DB_PATH.exists():
        DB_PATH.unlink()
    con = sqlite3.connect(DB_PATH)
    con.execute("PRAGMA foreign_keys = ON")
    create_schema(con)

    cur = con.cursor()

    # translations
    trans_rows = []
    for i, spec in enumerate(ZH_TRANSLATIONS):
        trans_rows.append((
            spec["code"], spec["name"], spec["short_name"], "中文", "zh", "ltr",
            spec["year"], "转载请注明译者与出处", spec["note"],
            "salaamalykum/quran-semantic-search（译文文本遵循各自译者/出版方权利）",
            "https://github.com/salaamalykum/quran-semantic-search", None, i,
        ))
    next_order = len(ZH_TRANSLATIONS)
    ar_specs = list(AR_TRANSLATIONS) if simple_texts else AR_TRANSLATIONS[:1]
    for spec in ar_specs:
        trans_rows.append((
            spec["code"], spec["name"], spec["short_name"], "阿拉伯文", "ar", "rtl",
            spec["year"], "CC BY 3.0（Tanzil，逐字使用）",
            f"{TANZIL_NOTICE} | {spec['note']}",
            "risan/quran-json / malekverse/quran-dataset",
            "https://github.com/risan/quran-json", "Tanzil Project", next_order,
        ))
        next_order += 1
    cur.executemany(
        """INSERT INTO translations(code,name,short_name,language,lang,direction,year,
           license,license_note,source,source_url,attribution,sort_order)
           VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)""",
        trans_rows,
    )
    trans_ids = {code: i for i, (code, *_rest) in enumerate(trans_rows, start=1)}

    # surahs
    surah_rows = []
    for c in chapters:
        s = c["id"]
        curated = cur_by_id[s]
        words = sum(int(r["no_of_word_ayah"]) for r in mv if r["surah_no"] == s)
        rev = "meccan" if c["type"] == "meccan" else "medinan"
        key_ref = curated.get("key_ayah", "")
        # key_ayah_text：取马坚译文
        m = re.match(r"^(\d+):(\d+)(?:-(\d+))?$", key_ref)
        key_text = ""
        if m:
            s2, a1, a2 = int(m.group(1)), int(m.group(2)), int(m.group(3) or m.group(2))
            parts = []
            for a in range(a1, a2 + 1):
                parts.append(zh_data["zh-majian"].get((s2, a), ""))
            key_text = " / ".join(p for p in parts if p)
        surah_rows.append((
            s, c["name"], c["transliteration"], c["translation"], curated["name_zh"],
            rev, int(c["total_verses"]), words, curated.get("intro", ""),
            key_ref, key_text, 0, 0,
        ))
    cur.executemany(
        """INSERT INTO surahs(id,name_ar,name_roman,name_en,name_zh,revelation,
           ayah_count,word_count,intro,key_ayah_ref,key_ayah_text,start_juz,end_juz)
           VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)""",
        surah_rows,
    )

    # verses + FTS（每行独立 rowid；FTS rowid 与中文译文行对应）
    fts_rows = []
    mv_index = {(int(r["surah_no"]), int(r["ayah_no_surah"])): r for r in mv}
    for s in range(1, SURAH_COUNT + 1):
        for a in range(1, ayah_count_by_surah[s] + 1):
            ar_text = mv_index[(s, a)]["ayah_ar"]
            rowids = []
            for code, text in ([("ar-uthmani", ar_text)]
                               + ([("ar-simple", simple_texts[(s, a)])] if simple_texts else [])
                               + [(spec["code"], zh_data[spec["code"]][(s, a)]) for spec in ZH_TRANSLATIONS]):
                cur.execute(
                    "INSERT INTO verses(translation_id,surah_id,ayah,text) VALUES (?,?,?,?)",
                    (trans_ids[code], s, a, text),
                )
                rowids.append((code, cur.lastrowid))
            for code, rid in rowids:
                if code.startswith("zh-") and zh_data[code][(s, a)]:
                    fts_rows.append((rid, zh_data[code][(s, a)]))

    # 分块插入 FTS，避免单条 SQL 过长
    CHUNK = 2000
    for i in range(0, len(fts_rows), CHUNK):
        cur.executemany("INSERT INTO verses_fts(rowid, text) VALUES (?,?)",
                        fts_rows[i:i + CHUNK])

    # ayah_meta
    meta_rows = []
    seq = 0
    for s in range(1, SURAH_COUNT + 1):
        for a in range(1, ayah_count_by_surah[s] + 1):
            seq += 1
            r = mv_index[(s, a)]
            meta_rows.append((s, a, seq, int(r["juz_no"]), int(r["hizb_quarter"]),
                              int(r["manzil_no"]), int(r["ruko_no"]),
                              1 if r["sajah_ayah"] else 0))
    cur.executemany(
        "INSERT INTO ayah_meta(surah_id,ayah,global_id,juz,hizb,manzil,ruku,sajda) VALUES (?,?,?,?,?,?,?,?)",
        meta_rows,
    )

    # 每章 start_juz / end_juz
    for s in range(1, SURAH_COUNT + 1):
        jz = [r[0] for r in cur.execute(
            "SELECT DISTINCT juz FROM ayah_meta WHERE surah_id=? ORDER BY juz", (s,))]
        cur.execute("UPDATE surahs SET start_juz=?, end_juz=? WHERE id=?",
                    (jz[0], jz[-1], s))

    # encyclopedia
    for i, e in enumerate(encyc_cur):
        cur.execute(
            "INSERT INTO encyclopedia(slug,name,name_en,category,summary,sort_order) VALUES (?,?,?,?,?,?)",
            (e["slug"], e["title"], e.get("name_en", ""), e["category"], e["text"], i),
        )

    # topics
    for i, t in enumerate(topics_cur):
        cur.execute(
            "INSERT INTO topics(slug,name,name_en,description,tone,sort_order) VALUES (?,?,?,?,?,?)",
            (t["slug"], t["title"], t.get("title_en", ""), t["description"], TONES[i % 5], i),
        )
        tid = cur.lastrowid
        for pos, (s, a) in enumerate(t["refs"], start=1):
            cur.execute(
                "INSERT INTO topic_ayahs(topic_id,position,surah_id,ayah,ref) VALUES (?,?,?,?,?)",
                (tid, pos, s, a, f"{s}:{a}"),
            )

    # daily_ayahs
    for d in daily_cur:
        m = re.match(r"^(\d+):(\d+)(?:-(\d+))?$", d["ref"])
        assert m, f"每日金句引用格式错误：{d['ref']}"
        s, a1 = int(m.group(1)), int(m.group(2))
        a2 = int(m.group(3) or m.group(2))
        cur.execute(
            "INSERT INTO daily_ayahs(ref,surah_id,ayah_start,ayah_end,note) VALUES (?,?,?,?,?)",
            (d["ref"], s, a1, a2, d["note"]),
        )

    # ---------- 读经计划 ----------
    # 自编计划
    for i, p in enumerate(plans_cur):
        cur.execute(
            "INSERT INTO reading_plans(id,title,subtitle,description,days,tag,tone,sort_order) VALUES (?,?,?,?,?,?,?,?)",
            (p["id"], p["title"], p.get("subtitle", ""), p.get("subtitle", ""),
             len(p["days"]), "选读", TONES[i % 5], i),
        )
        for day, d in enumerate(p["days"], start=1):
            m = re.match(r"^(\d+):(\d+)(?:-(\d+))?$", d["ref"])
            assert m, f"计划 {p['id']} 第 {day} 天引用格式错误：{d['ref']}"
            s, a1 = int(m.group(1)), int(m.group(2))
            a2 = int(m.group(3) or a1)
            if m.group(3) is None and "count" in d:
                a2 = a1 + int(d["count"]) - 1
            a2 = min(a2, ayah_count_by_surah[s])
            readings = json.dumps([[s, a1, a2]], ensure_ascii=False)
            cur.execute("INSERT INTO plan_days(plan_id,day,title,readings) VALUES (?,?,?,?)",
                        (p["id"], day, d["title"], readings))

    # 自动切分计划：把 6236 节切为 N 天（在章节边界处优先断开）
    def global_order():
        order = []  # (surah, ayah)
        for s in range(1, SURAH_COUNT + 1):
            for a in range(1, ayah_count_by_surah[s] + 1):
                order.append((s, a))
        return order

    def chunk_by_days(n_days: int):
        order = global_order()
        total = len(order)
        base = total // n_days
        rem = total % n_days
        chunks = []
        idx = 0
        for d in range(n_days):
            size = base + (1 if d < rem else 0)
            chunks.append(order[idx:idx + size])
            idx += size
        return chunks

    def segments(chunk):
        """把一段连续 (surah,ayah) 序列折叠为 [[surah,a1,a2],...]"""
        segs = []
        for s, a in chunk:
            if segs and segs[-1][0] == s and segs[-1][2] == a - 1:
                segs[-1][2] = a
            else:
                segs.append([s, a, a])
        return segs

    def seg_label(segs):
        first, last = segs[0], segs[-1]
        if len(segs) == 1:
            s, a1, a2 = first
            if a1 == a2:
                return f"第 {s} 章 {a1} 节"
            return f"第 {s} 章 {a1}–{a2} 节"
        return f"第 {first[0]} 章 {first[1]} 节 – 第 {last[0]} 章 {last[2]} 节"

    generated = [
        ("juz30", "月读计划 · 30 卷", "每天诵读一卷（Juz），30 天通读全经",
         "按传诵传统把全经分为 30 卷，每天一卷，莱麦丹月的经典读法。", 30, "通读"),
        ("year365", "一年通读 · 365 天", "每天约 17 节，365 天通读全经",
         "按经文顺序切分，每天约 17 节，适合长期陪伴式阅读。", 365, "通读"),
        ("half180", "半年通读 · 180 天", "每天约 35 节，180 天通读全经",
         "按经文顺序切分，每天约 35 节。", 180, "通读"),
        ("quarter90", "三月通读 · 90 天", "每天约 70 节，90 天通读全经",
         "按经文顺序切分，每天约 70 节，适合假期或集中阅读。", 90, "通读"),
    ]
    for pid, title, subtitle, desc, days, tag in generated:
        tone = TONES[len(title) % 5]
        cur.execute(
            "INSERT INTO reading_plans(id,title,subtitle,description,days,tag,tone,sort_order) VALUES (?,?,?,?,?,?,?,?)",
            (pid, title, subtitle, desc, days, tag, tone, 100),
        )
        if pid == "juz30":
            # 按卷切分
            by_juz = {}
            for s, a, gid, jz, *_r in cur.execute(
                "SELECT surah_id,ayah,global_id,juz FROM ayah_meta ORDER BY global_id"
            ):
                by_juz.setdefault(jz, []).append((s, a))
            day_chunks = [by_juz[j] for j in sorted(by_juz)]
        else:
            day_chunks = chunk_by_days(days)
        for day, chunk in enumerate(day_chunks, start=1):
            segs = segments(chunk)
            readings = json.dumps(segs, ensure_ascii=False)
            cur.execute("INSERT INTO plan_days(plan_id,day,title,readings) VALUES (?,?,?,?)",
                        (pid, day, seg_label(segs), readings))

    # data_sources
    sources = [
        ("malekverse/quran-dataset（阿拉伯文乌斯曼体全文与卷/段/叩头标记）",
         "https://github.com/malekverse/quran-dataset", "数据公共领域性质（古兰经原文）；元数据整理遵循仓库说明",
         "阿文原文、juz/hizb/manzil/ruku/叩头位置", "Hafs 传诵，6236 节，v1.2 校正版"),
        ("risan/quran-json（章元数据）",
         "https://github.com/risan/quran-json", "数据集 CC BY-SA 4.0；章元数据源自 Tanzil（CC BY 3.0，逐字使用）",
         "114 章名/转写/启示时期/节数", "Tanzil Quran Text. Copyright (C) 2007-2021 Tanzil Project"),
        ("salaamalykum/quran-semantic-search（五个中文译本）",
         "https://github.com/salaamalykum/quran-semantic-search", "源代码 MIT；译文文本遵循各自译者/出版方权利，转载须署名",
         "马坚、马金鹏、王静斋、仝道章、马仲刚译本", "每译本 6236 节；马金鹏 11 节、仝道章 1 节上游缺文"),
        ("本仓库自编研读资料（章导读/主题/百科/每日金句/计划）",
         "", "随项目代码（MIT）", "surahs_zh/topics_zh/encyclopedia_zh/daily_zh/plans", "自编，仅供参考，请以原文与学者注释为准"),
    ]
    cur.executemany("INSERT INTO data_sources(name,url,license,usage,note) VALUES (?,?,?,?,?)", sources)

    # meta
    zh_verses = cur.execute(
        "SELECT COUNT(*) FROM verses WHERE translation_id IN (%s) AND text<>''"
        % ",".join("?" * len(ZH_TRANSLATIONS)),
        [trans_ids[s["code"]] for s in ZH_TRANSLATIONS],
    ).fetchone()[0]
    ar_ids = [trans_ids[s["code"]] for s in ar_specs]
    ar_verses = cur.execute(
        "SELECT COUNT(*) FROM verses WHERE text<>'' AND translation_id IN (%s)"
        % ",".join("?" * len(ar_ids)), ar_ids).fetchone()[0]
    stats = {
        "schema_version": "1",
        "app_name": "明灯 · 中文古兰经研读",
        "app_version": "1.0.0",
        "data_version": "1",
        "built_at": date.today().isoformat(),
        "surahs": SURAH_COUNT,
        "ayahs_total": TOTAL_AYAHS,
        "translations": len(trans_rows),
        "verses_total": cur.execute("SELECT COUNT(*) FROM verses").fetchone()[0],
        "verses_zh_nonempty": zh_verses,
        "verses_ar_nonempty": ar_verses,
        "juz": 30, "hizb_quarters": 240, "sajdas": 15,
        "topics": len(topics_cur), "topic_ayahs": len(topics_cur) * 10,
        "encyclopedia": len(encyc_cur), "daily_ayahs": len(daily_cur),
        "plans": cur.execute("SELECT COUNT(*) FROM reading_plans").fetchone()[0],
        "plan_days": cur.execute("SELECT COUNT(*) FROM plan_days").fetchone()[0],
        "default_translation": "zh-majian",
    }
    for k, v in stats.items():
        cur.execute("INSERT INTO meta(key,value) VALUES (?,?)", (k, str(v)))

    con.commit()

    # FTS 完整性校验
    n_fts = cur.execute("SELECT COUNT(*) FROM verses_fts").fetchone()[0]
    print(f"FTS 索引行数: {n_fts}（期望 {zh_verses}）")
    assert n_fts == zh_verses

    # integrity 快检 + 分析 + 压缩
    r = cur.execute("PRAGMA quick_check").fetchone()[0]
    assert r == "ok", f"quick_check 失败: {r}"
    cur.execute("ANALYZE")
    con.commit()
    cur.execute("VACUUM")
    con.commit()
    con.close()

    size_mb = DB_PATH.stat().st_size / 1024 / 1024
    print(f"构建完成: {DB_PATH} ({size_mb:.1f} MB)")
    for k, v in stats.items():
        print(f"  {k}: {v}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
