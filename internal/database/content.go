package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// ---------- 通用格式化 ----------

// formatAyahLabel 生成 “黄牛章 255” 或 “黄牛章 255–258” 形式的引用标签。
func formatAyahLabel(s Surah, ayah, endAyah int) string {
	if ayah <= 0 {
		return s.Name
	}
	if endAyah <= ayah {
		return fmt.Sprintf("%s %d", s.Name, ayah)
	}
	return fmt.Sprintf("%s %d–%d", s.Name, ayah, endAyah)
}

func (d *DB) translationID(code string) (int, bool) {
	if code == "" {
		code = "zh-majian"
	}
	t, ok := d.translationByCode(code)
	return t.ID, ok
}

// ayahText 取一节经文，找不到时回退到马坚译本。
func (d *DB) ayahText(ctx context.Context, tid, surah, ayah int) string {
	var text string
	err := d.sql.QueryRowContext(ctx,
		`SELECT text FROM verses WHERE translation_id=? AND surah_id=? AND ayah=?`,
		tid, surah, ayah).Scan(&text)
	if err == nil {
		return text
	}
	if tid != 1 {
		if err = d.sql.QueryRowContext(ctx,
			`SELECT text FROM verses WHERE translation_id=1 AND surah_id=? AND ayah=?`,
			surah, ayah).Scan(&text); err == nil {
			return text
		}
	}
	return ""
}

// ayahTextRange 取从 ayah 到同一章 endAyah 之间第一个非空文本。
func (d *DB) ayahTextRange(ctx context.Context, tid, surah, ayah, endAyah int) string {
	if endAyah < ayah {
		endAyah = ayah
	}
	var text string
	err := d.sql.QueryRowContext(ctx, `
		SELECT text FROM verses
		WHERE translation_id=? AND surah_id=? AND ayah>=? AND ayah<=? AND text<>''
		ORDER BY ayah LIMIT 1`, tid, surah, ayah, endAyah).Scan(&text)
	if err != nil && tid != 1 {
		err = d.sql.QueryRowContext(ctx, `
			SELECT text FROM verses
			WHERE translation_id=1 AND surah_id=? AND ayah>=? AND ayah<=? AND text<>''
			ORDER BY ayah LIMIT 1`, surah, ayah, endAyah).Scan(&text)
	}
	if err != nil {
		return ""
	}
	return text
}

// ayahTextJoined 取一段连续经节并拼接（用于每日经文的范围经文）。
func (d *DB) ayahTextJoined(ctx context.Context, tid, surah, startAyah, endAyah int) string {
	rows, err := d.sql.QueryContext(ctx, `
		SELECT text FROM verses WHERE translation_id=? AND surah_id=? AND ayah>=? AND ayah<=? AND text<>''
		ORDER BY ayah`, tid, surah, startAyah, endAyah)
	if err != nil {
		return ""
	}
	defer rows.Close()
	var sb strings.Builder
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err == nil {
			if sb.Len() > 0 {
				sb.WriteString(" ")
			}
			sb.WriteString(t)
		}
	}
	return sb.String()
}

func surahLabel(s Surah) string {
	return fmt.Sprintf("%s %s", s.Name, s.Roman)
}

// ---------- Bootstrap / 每日经文 ----------

// DailyAyah 返回当天的经文（按一年中的第几天轮换）。
func (d *DB) DailyAyah(ctx context.Context, now time.Time) (DailyAyah, error) {
	var total int
	if err := d.sql.QueryRowContext(ctx, `SELECT COUNT(*) FROM daily_ayahs`).Scan(&total); err != nil {
		return DailyAyah{}, err
	}
	if total == 0 {
		return DailyAyah{}, ErrNotFound
	}
	idx := (now.YearDay() - 1) % total
	var da DailyAyah
	var id int
	err := d.sql.QueryRowContext(ctx, `
		SELECT id, ref, surah_id, ayah_start, ayah_end, note
		FROM daily_ayahs ORDER BY id LIMIT 1 OFFSET ?`, idx).
		Scan(&id, &da.Ref, &da.SurahID, &da.AyahStart, &da.AyahEnd, &da.Note)
	if err != nil {
		return DailyAyah{}, err
	}
	s, ok := d.surahByID(da.SurahID)
	if !ok {
		return DailyAyah{}, ErrNotFound
	}
	da.SurahCode = s.Code
	da.SurahName = s.Name
	da.Date = now.Format("2006-01-02")
	da.DateLabel = fmt.Sprintf("%d年%d月%d日 · %s", now.Year(), int(now.Month()), now.Day(), weekdayZH(now.Weekday()))
	da.Text = d.ayahTextJoined(ctx, 1, da.SurahID, da.AyahStart, da.AyahEnd)
	da.Ref = formatAyahLabel(s, da.AyahStart, da.AyahEnd)
	return da, nil
}

func weekdayZH(w time.Weekday) string {
	return [...]string{"星期日", "星期一", "星期二", "星期三", "星期四", "星期五", "星期六"}[int(w)]
}

// DailyAyahByID 按编号返回经文，用于“换一句”等场景。
func (d *DB) DailyAyahByID(ctx context.Context, id int) (DailyAyah, error) {
	var da DailyAyah
	var sid int
	err := d.sql.QueryRowContext(ctx, `
		SELECT ref, surah_id, ayah_start, ayah_end, note FROM daily_ayahs WHERE id=?`, id).
		Scan(&da.Ref, &sid, &da.AyahStart, &da.AyahEnd, &da.Note)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return DailyAyah{}, ErrNotFound
		}
		return DailyAyah{}, err
	}
	s, _ := d.surahByID(sid)
	da.SurahID, da.SurahCode, da.SurahName = sid, s.Code, s.Name
	da.Text = d.ayahTextJoined(ctx, 1, sid, da.AyahStart, da.AyahEnd)
	da.Ref = formatAyahLabel(s, da.AyahStart, da.AyahEnd)
	return da, nil
}

// Bootstrap 返回启动所需的全部聚合数据。
func (d *DB) Bootstrap(ctx context.Context) (Bootstrap, error) {
	da, err := d.DailyAyah(ctx, time.Now())
	if err != nil {
		return Bootstrap{}, err
	}
	user, err := d.UserSummary(ctx, time.Now())
	if err != nil {
		return Bootstrap{}, err
	}
	return Bootstrap{
		App: d.App(), Stats: d.Stats(), Translations: d.Translations(), Surahs: d.Surahs(),
		JuzList: d.JuzList(), Sources: d.Sources(), Daily: da, User: user,
	}, nil
}

// ---------- 章（苏拉）与经文 ----------

// GetSurahDetail 返回一章详情（含是否显示章首太斯米）。
func (d *DB) GetSurahDetail(ctx context.Context, id int) (SurahDetail, error) {
	s, ok := d.surahByID(id)
	if !ok {
		return SurahDetail{}, ErrNotFound
	}
	return SurahDetail{Surah: s, Basmala: id != 1 && id != 9}, nil
}

func (d *DB) surahRef(surahID int) *AyahRef {
	s, ok := d.surahByID(surahID)
	if !ok {
		return nil
	}
	return &AyahRef{SurahID: surahID, Ayah: 1, Label: s.Name}
}

func (d *DB) prevSurah(surahID int) *AyahRef {
	if surahID > 1 {
		return d.surahRef(surahID - 1)
	}
	return nil
}

func (d *DB) nextSurah(surahID int) *AyahRef {
	if surahID < len(d.Surahs()) {
		return d.surahRef(surahID + 1)
	}
	return nil
}

// GetPassage 返回一章的多译本经文。versions 最多 4 个；第一个为对照基准。
func (d *DB) GetPassage(ctx context.Context, surahID int, versions []string) (Passage, error) {
	s, ok := d.surahByID(surahID)
	if !ok {
		return Passage{}, ErrNotFound
	}
	if len(versions) == 0 {
		versions = []string{"zh-majian"}
	}
	seen := map[string]bool{}
	cleaned := make([]string, 0, 4)
	for _, v := range versions {
		v = strings.ToLower(strings.TrimSpace(v))
		if v == "" || seen[v] {
			continue
		}
		if _, ok := d.translationByCode(v); !ok {
			continue
		}
		seen[v] = true
		cleaned = append(cleaned, v)
		if len(cleaned) == 4 {
			break
		}
	}
	if len(cleaned) == 0 {
		return Passage{}, fmt.Errorf("%w: 未知译本", ErrBadRequest)
	}

	// 查询涉及的译本经文（利用 (translation_id, surah_id, ayah) 唯一索引）
	tids := make([]any, 0, len(cleaned))
	for _, code := range cleaned {
		tid, _ := d.translationID(code)
		tids = append(tids, tid)
	}
	ph := strings.TrimRight(strings.Repeat("?,", len(tids)), ",")
	rows, err := d.sql.QueryContext(ctx, fmt.Sprintf(`
		SELECT translation_id, ayah, text FROM verses
		WHERE translation_id IN (%s) AND surah_id=? ORDER BY translation_id, ayah`, ph), append(tids, surahID)...)
	if err != nil {
		return Passage{}, err
	}
	defer rows.Close()
	byTID := map[int][]PassageVerse{}
	for rows.Next() {
		var tid, ayah int
		var text string
		if err := rows.Scan(&tid, &ayah, &text); err != nil {
			return Passage{}, err
		}
		byTID[tid] = append(byTID[tid], PassageVerse{Ayah: ayah, Text: text})
	}
	if err := rows.Err(); err != nil {
		return Passage{}, err
	}

	var juz int
	_ = d.sql.QueryRowContext(ctx,
		`SELECT juz FROM ayah_meta WHERE surah_id=? AND ayah=1`, surahID).Scan(&juz)

	out := Passage{
		Surah: d.lightSurah(s),
		Prev:  d.prevSurah(surahID), Next: d.nextSurah(surahID),
		Juz:      juz,
		Versions: make([]PassageVersion, 0, len(cleaned)),
	}
	available := 0
	for _, code := range cleaned {
		t, _ := d.translationByCode(code)
		verseList := byTID[t.ID]
		if verseList == nil {
			verseList = []PassageVerse{}
		}
		if len(verseList) > 0 {
			available++
		}
		out.Versions = append(out.Versions, PassageVersion{
			Code: t.Code, Name: t.Name, Short: t.Short, Lang: t.Lang, Dir: t.Direction,
			Available: len(verseList) > 0, Verses: verseList,
		})
	}
	if available == 0 {
		return Passage{}, fmt.Errorf("%w: 所选译本不包含这一章", ErrNotFound)
	}
	return out, nil
}

// ---------- 百科 ----------

var encyclopediaCategoryOrder = []string{"术语", "概念", "地点", "人物", "礼仪", "经文"}

// ListEncyclopedia 返回全部百科词条与分类统计。
func (d *DB) ListEncyclopedia(ctx context.Context) (EncyclopediaList, error) {
	rows, err := d.sql.QueryContext(ctx, `
		SELECT id, slug, name, category, summary FROM encyclopedia
		ORDER BY CASE category WHEN '术语' THEN 1 WHEN '概念' THEN 2 WHEN '地点' THEN 3
		         WHEN '人物' THEN 4 WHEN '礼仪' THEN 5 WHEN '经文' THEN 6 ELSE 9 END, sort_order`)
	if err != nil {
		return EncyclopediaList{}, err
	}
	defer rows.Close()
	out := EncyclopediaList{Categories: make([]EncyclopediaCategory, 0, 6), Entries: make([]EncyclopediaEntry, 0, 40)}
	counts := map[string]int{}
	for rows.Next() {
		var e EncyclopediaEntry
		if err := rows.Scan(&e.ID, &e.Slug, &e.Name, &e.Category, &e.Summary); err != nil {
			return EncyclopediaList{}, err
		}
		out.Entries = append(out.Entries, e)
		counts[e.Category]++
	}
	if err := rows.Err(); err != nil {
		return EncyclopediaList{}, err
	}
	for _, c := range encyclopediaCategoryOrder {
		if counts[c] > 0 {
			out.Categories = append(out.Categories, EncyclopediaCategory{Name: c, Count: counts[c]})
		}
	}
	return out, nil
}

// GetEncyclopediaDetail 返回词条与相关词条。
func (d *DB) GetEncyclopediaDetail(ctx context.Context, slug string) (EncyclopediaDetail, error) {
	var entry EncyclopediaEntry
	err := d.sql.QueryRowContext(ctx, `
		SELECT id, slug, name, category, summary FROM encyclopedia WHERE slug=?`, slug).
		Scan(&entry.ID, &entry.Slug, &entry.Name, &entry.Category, &entry.Summary)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return EncyclopediaDetail{}, ErrNotFound
		}
		return EncyclopediaDetail{}, err
	}
	detail := EncyclopediaDetail{EncyclopediaEntry: entry, Related: []EncyclopediaLink{}}
	rows, err := d.sql.QueryContext(ctx, `
		SELECT slug, name, category FROM encyclopedia WHERE slug<>? ORDER BY sort_order`, slug)
	if err != nil {
		return EncyclopediaDetail{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var link EncyclopediaLink
		if err := rows.Scan(&link.Slug, &link.Name, &link.Category); err != nil {
			return EncyclopediaDetail{}, err
		}
		if link.Category == entry.Category {
			detail.Related = append(detail.Related, link)
			if len(detail.Related) == 4 {
				break
			}
		}
	}
	return detail, rows.Err()
}

// ---------- 主题经文 ----------

// ListTopics 返回所有主题及预览经节。
func (d *DB) ListTopics(ctx context.Context) ([]TopicSummary, error) {
	rows, err := d.sql.QueryContext(ctx, `SELECT id, slug, name, description, tone FROM topics ORDER BY sort_order`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	type topicRow struct {
		id              int
		slug, name, desc, tone string
	}
	var list []topicRow
	for rows.Next() {
		var t topicRow
		if err := rows.Scan(&t.id, &t.slug, &t.name, &t.desc, &t.tone); err != nil {
			return nil, err
		}
		list = append(list, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]TopicSummary, 0, len(list))
	for _, t := range list {
		ts := TopicSummary{Slug: t.slug, Name: t.name, Description: t.desc, Tone: t.tone}
		_ = d.sql.QueryRowContext(ctx, `SELECT COUNT(*) FROM topic_ayahs WHERE topic_id=?`, t.id).Scan(&ts.Count)
		var s, a int
		var ref string
		if err := d.sql.QueryRowContext(ctx, `
			SELECT surah_id, ayah, ref FROM topic_ayahs WHERE topic_id=? ORDER BY position LIMIT 1`, t.id).
			Scan(&s, &a, &ref); err == nil {
			if sr, err := d.scriptureRefFromParts(ctx, s, a, a, "zh-majian"); err == nil {
				sr.Ref = ref
				ts.Preview = sr
			}
		}
		out = append(out, ts)
	}
	return out, nil
}

// GetTopicDetail 返回主题下的所有经文。
func (d *DB) GetTopicDetail(ctx context.Context, slug string) (TopicDetail, error) {
	var id int
	var td TopicDetail
	err := d.sql.QueryRowContext(ctx, `SELECT id, slug, name, description, tone FROM topics WHERE slug=?`, slug).
		Scan(&id, &td.Slug, &td.Name, &td.Description, &td.Tone)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return TopicDetail{}, ErrNotFound
		}
		return TopicDetail{}, err
	}
	rows, err := d.sql.QueryContext(ctx, `
		SELECT surah_id, ayah, ref FROM topic_ayahs WHERE topic_id=? ORDER BY position`, id)
	if err != nil {
		return TopicDetail{}, err
	}
	defer rows.Close()
	td.Ayahs = []ScriptureRef{}
	for rows.Next() {
		var s, a int
		var ref string
		if err := rows.Scan(&s, &a, &ref); err != nil {
			return TopicDetail{}, err
		}
		sr, err := d.scriptureRefFromParts(ctx, s, a, a, "zh-majian")
		if err != nil {
			continue
		}
		sr.Ref = ref
		td.Ayahs = append(td.Ayahs, sr)
	}
	if err := rows.Err(); err != nil {
		return TopicDetail{}, err
	}
	td.Count = len(td.Ayahs)
	return td, nil
}

// ---------- 经文引用解析（百科/主题/每日） ----------

func (d *DB) scriptureRefFromParts(ctx context.Context, s, a, endA int, version string) (ScriptureRef, error) {
	surah, ok := d.surahByID(s)
	if !ok {
		return ScriptureRef{}, ErrNotFound
	}
	tid, ok := d.translationID(version)
	if !ok {
		tid = 1
	}
	if endA < a {
		endA = a
	}
	sr := ScriptureRef{
		SurahID: s, SurahCode: surah.Code, SurahName: surah.Name,
		Ayah: a, EndAyah: endA,
		Ref:   fmt.Sprintf("%d:%d", s, a),
		Label: formatAyahLabel(surah, a, endA),
		Text:  d.ayahTextRange(ctx, tid, s, a, endA),
	}
	return sr, nil
}

// scriptureRefFromString 解析形如 "2:255" 或 "2.255-258" 的引用。
func (d *DB) scriptureRefFromString(ctx context.Context, raw string, tid int) (ScriptureRef, error) {
	s, a, endA, err := splitSimpleRef(raw)
	if err != nil {
		return ScriptureRef{}, err
	}
	surah, ok := d.surahByID(s)
	if !ok {
		return ScriptureRef{}, ErrNotFound
	}
	if tid == 0 {
		tid = 1
	}
	sr := ScriptureRef{
		SurahID: s, SurahCode: surah.Code, SurahName: surah.Name,
		Ayah: a, EndAyah: endA,
		Ref:   fmt.Sprintf("%d:%d", s, a),
		Label: formatAyahLabel(surah, a, endA),
		Text:  d.ayahTextRange(ctx, tid, s, a, endA),
	}
	return sr, nil
}

// splitSimpleRef 解析 "章:节" / "章.节-节"。
func splitSimpleRef(raw string) (surah, ayah, endAyah int, err error) {
	raw = strings.TrimSpace(raw)
	neg := strings.IndexByte(raw, '-')
	base := raw
	if neg >= 0 {
		base = raw[:neg]
		endPart := raw[neg+1:]
		_, err = fmt.Sscanf(endPart, "%d", &endAyah)
		if err != nil {
			return 0, 0, 0, fmt.Errorf("%w: 无效引用 %q", ErrBadRequest, raw)
		}
	}
	sep := strings.IndexAny(base, ":.：")
	if sep < 0 {
		if _, err = fmt.Sscanf(base, "%d", &surah); err != nil {
			return 0, 0, 0, fmt.Errorf("%w: 无效引用 %q", ErrBadRequest, raw)
		}
		return surah, 1, endAyah, nil
	}
	if _, err = fmt.Sscanf(base[:sep], "%d", &surah); err != nil {
		return 0, 0, 0, fmt.Errorf("%w: 无效引用 %q", ErrBadRequest, raw)
	}
	if _, err = fmt.Sscanf(base[sep+1:], "%d", &ayah); err != nil {
		return 0, 0, 0, fmt.Errorf("%w: 无效引用 %q", ErrBadRequest, raw)
	}
	return surah, ayah, endAyah, nil
}

// ---------- 阅读计划 ----------

func todayDate(now time.Time) string { return now.Format("2006-01-02") }

func parseYMD(s string) (time.Time, bool) {
	t, err := time.Parse("2006-01-02", s)
	return t, err == nil
}

// daysBetween 返回 from 到 to 相差的日历天数（to - from）。
func daysBetween(from, to string) int {
	f, ok1 := parseYMD(from)
	t, ok2 := parseYMD(to)
	if !ok1 || !ok2 {
		return 0
	}
	return int(t.Sub(f).Hours() / 24)
}

type planUserState struct {
	started       bool
	startDate     string
	completedDays int
	todayDay      int
	finished      bool
	todayDone     bool
	todayTitle    string
}

func (d *DB) loadPlanState(ctx context.Context, planID string, totalDays int, now time.Time) (planUserState, error) {
	var st planUserState
	var startDate string
	err := d.sql.QueryRowContext(ctx, `SELECT start_date FROM user_plans WHERE plan_id=?`, planID).Scan(&startDate)
	if errors.Is(err, sql.ErrNoRows) {
		return st, nil
	}
	if err != nil {
		return st, err
	}
	st.started, st.startDate = true, startDate
	if err := d.sql.QueryRowContext(ctx, `SELECT COUNT(*) FROM plan_progress WHERE plan_id=?`, planID).Scan(&st.completedDays); err != nil {
		return st, err
	}
	elapsed := daysBetween(startDate, todayDate(now))
	if elapsed < 0 {
		elapsed = 0
	}
	day := elapsed + 1
	if day < 1 {
		day = 1
	}
	if day > totalDays {
		day = totalDays
	}
	st.todayDay = day
	st.finished = st.completedDays >= totalDays
	var doneCount int
	_ = d.sql.QueryRowContext(ctx, `SELECT COUNT(*) FROM plan_progress WHERE plan_id=? AND day=?`, planID, day).Scan(&doneCount)
	st.todayDone = doneCount > 0
	_ = d.sql.QueryRowContext(ctx, `SELECT title FROM plan_days WHERE plan_id=? AND day=?`, planID, day).Scan(&st.todayTitle)
	return st, nil
}

func buildPlanSummary(p PlanSummary, st planUserState) PlanSummary {
	p.Started = st.started
	p.StartDate = st.startDate
	p.CompletedDays = st.completedDays
	p.TodayDay = st.todayDay
	p.Finished = st.finished
	p.TodayDone = st.todayDone
	p.TodayTitle = st.todayTitle
	if p.Days > 0 {
		p.Percent = float64(st.completedDays) / float64(p.Days) * 100
		if p.Percent > 100 {
			p.Percent = 100
		}
	}
	p.Percent = round1(p.Percent)
	return p
}

func round1(f float64) float64 {
	if f >= 0 {
		return float64(int(f*10+0.5)) / 10
	}
	return float64(int(f*10-0.5)) / 10
}

// ListPlans 返回全部读经计划及用户进度。
func (d *DB) ListPlans(ctx context.Context) ([]PlanSummary, error) {
	now := time.Now()
	rows, err := d.sql.QueryContext(ctx, `
		SELECT id, title, subtitle, description, days, tag, tone FROM reading_plans ORDER BY sort_order`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var base []PlanSummary
	for rows.Next() {
		var p PlanSummary
		if err := rows.Scan(&p.ID, &p.Title, &p.Subtitle, &p.Description, &p.Days, &p.Tag, &p.Tone); err != nil {
			return nil, err
		}
		base = append(base, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]PlanSummary, 0, len(base))
	for _, p := range base {
		st, err := d.loadPlanState(ctx, p.ID, p.Days, now)
		if err != nil {
			return nil, err
		}
		out = append(out, buildPlanSummary(p, st))
	}
	return out, nil
}

// GetPlan 返回计划详情（含逐日安排）。
func (d *DB) GetPlan(ctx context.Context, id string) (PlanDetail, error) {
	var p PlanDetail
	err := d.sql.QueryRowContext(ctx, `
		SELECT id, title, subtitle, description, days, tag, tone FROM reading_plans WHERE id=?`, id).
		Scan(&p.ID, &p.Title, &p.Subtitle, &p.Description, &p.Days, &p.Tag, &p.Tone)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return PlanDetail{}, ErrNotFound
		}
		return PlanDetail{}, err
	}
	now := time.Now()
	st, err := d.loadPlanState(ctx, id, p.Days, now)
	if err != nil {
		return PlanDetail{}, err
	}
	p.PlanSummary = buildPlanSummary(p.PlanSummary, st)

	// 已完成天数集合
	done := map[int]bool{}
	drows, err := d.sql.QueryContext(ctx, `SELECT day FROM plan_progress WHERE plan_id=?`, id)
	if err != nil {
		return PlanDetail{}, err
	}
	for drows.Next() {
		var day int
		if err := drows.Scan(&day); err == nil {
			done[day] = true
		}
	}
	drows.Close()

	rows, err := d.sql.QueryContext(ctx, `SELECT day, title, readings FROM plan_days WHERE plan_id=? ORDER BY day`, id)
	if err != nil {
		return PlanDetail{}, err
	}
	defer rows.Close()
	p.Schedule = make([]PlanDay, 0, p.Days)
	for rows.Next() {
		var pd PlanDay
		var raw string
		if err := rows.Scan(&pd.Day, &pd.Title, &raw); err != nil {
			return PlanDetail{}, err
		}
		pd.Done = done[pd.Day]
		pd.IsToday = st.started && pd.Day == st.todayDay
		var rr [][]int
		if err := json.Unmarshal([]byte(raw), &rr); err != nil {
			return PlanDetail{}, fmt.Errorf("计划 %s 第 %d 天数据损坏：%w", id, pd.Day, err)
		}
		pd.Readings = make([]PlanReading, 0, len(rr))
		for _, r := range rr {
			if len(r) != 3 {
				continue
			}
			s, ok := d.surahByID(r[0])
			if !ok {
				continue
			}
			a1, a2 := r[1], r[2]
			if a2 < a1 {
				a2 = a1
			}
			if a2 > s.Ayahs {
				a2 = s.Ayahs
			}
			pd.Readings = append(pd.Readings, PlanReading{
				SurahID: s.ID, SurahName: s.Name,
				StartAyah: a1, EndAyah: a2,
				Label: fmt.Sprintf("%s %d–%d", s.Name, a1, a2),
			})
		}
		p.Schedule = append(p.Schedule, pd)
	}
	return p, rows.Err()
}

// StartPlan 开始（或重新开始）一个读经计划。
func (d *DB) StartPlan(ctx context.Context, id string, restart bool) (PlanDetail, error) {
	var exists int
	if err := d.sql.QueryRowContext(ctx, `SELECT COUNT(*) FROM reading_plans WHERE id=?`, id).Scan(&exists); err != nil {
		return PlanDetail{}, err
	}
	if exists == 0 {
		return PlanDetail{}, ErrNotFound
	}
	tx, err := d.sql.BeginTx(ctx, nil)
	if err != nil {
		return PlanDetail{}, err
	}
	defer tx.Rollback()
	now := time.Now()
	today := todayDate(now)
	if restart {
		if _, err := tx.ExecContext(ctx, `DELETE FROM plan_progress WHERE plan_id=?`, id); err != nil {
			return PlanDetail{}, err
		}
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO user_plans(plan_id, start_date, created_at) VALUES (?,?,?)
		ON CONFLICT(plan_id) DO UPDATE SET start_date=excluded.start_date`, id, today, now.Format(time.RFC3339))
	if err != nil {
		return PlanDetail{}, err
	}
	if err := tx.Commit(); err != nil {
		return PlanDetail{}, err
	}
	return d.GetPlan(ctx, id)
}

// SetPlanProgress 标记/取消某一天为已完成。
func (d *DB) SetPlanProgress(ctx context.Context, id string, req PlanProgressRequest) (PlanDetail, error) {
	var totalDays int
	err := d.sql.QueryRowContext(ctx, `SELECT days FROM reading_plans WHERE id=?`, id).Scan(&totalDays)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return PlanDetail{}, ErrNotFound
		}
		return PlanDetail{}, err
	}
	if req.Day < 1 || req.Day > totalDays {
		return PlanDetail{}, fmt.Errorf("%w: 天数超出范围", ErrBadRequest)
	}
	var started int
	if err := d.sql.QueryRowContext(ctx, `SELECT COUNT(*) FROM user_plans WHERE plan_id=?`, id).Scan(&started); err != nil {
		return PlanDetail{}, err
	}
	if started == 0 {
		return PlanDetail{}, fmt.Errorf("%w: 请先开始该计划", ErrBadRequest)
	}
	if req.Done {
		_, err = d.sql.ExecContext(ctx, `
			INSERT INTO plan_progress(plan_id, day, completed_at) VALUES (?,?,?)
			ON CONFLICT(plan_id, day) DO NOTHING`, id, req.Day, time.Now().Format(time.RFC3339))
	} else {
		_, err = d.sql.ExecContext(ctx, `DELETE FROM plan_progress WHERE plan_id=? AND day=?`, id, req.Day)
	}
	if err != nil {
		return PlanDetail{}, err
	}
	return d.GetPlan(ctx, id)
}

// AbandonPlan 退出计划并清除该计划的进度。
func (d *DB) AbandonPlan(ctx context.Context, id string) error {
	var exists int
	if err := d.sql.QueryRowContext(ctx, `SELECT COUNT(*) FROM reading_plans WHERE id=?`, id).Scan(&exists); err != nil {
		return err
	}
	if exists == 0 {
		return ErrNotFound
	}
	tx, err := d.sql.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM plan_progress WHERE plan_id=?`, id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM user_plans WHERE plan_id=?`, id); err != nil {
		return err
	}
	return tx.Commit()
}

// ---------- 随机经文 ----------

// RandomAyah 随机返回一节经文。
func (d *DB) RandomAyah(ctx context.Context, version string) (RandomAyah, error) {
	tid, ok := d.translationID(version)
	if !ok {
		tid = 1
	}
	var s, a int
	var text string
	err := d.sql.QueryRowContext(ctx, `
		SELECT surah_id, ayah, text FROM verses WHERE translation_id=? AND length(text) > 10 AND text<>''
		ORDER BY RANDOM() LIMIT 1`, tid).Scan(&s, &a, &text)
	if err != nil {
		return RandomAyah{}, err
	}
	surah, _ := d.surahByID(s)
	return RandomAyah{ScriptureRef: ScriptureRef{
		SurahID: s, SurahCode: surah.Code, SurahName: surah.Name,
		Ayah: a, EndAyah: a,
		Ref: fmt.Sprintf("%d:%d", s, a), Label: formatAyahLabel(surah, a, a), Text: text,
	}}, nil
}
