package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

var highlightColors = map[string]bool{"gold": true, "rose": true, "sage": true, "sky": true, "violet": true}

// RecordReading 记录一次章阅读：更新章进度与每日活跃。
func (d *DB) RecordReading(ctx context.Context, req ReadingProgressRequest) (UserSummary, error) {
	s, ok := d.surahByID(req.SurahID)
	if !ok {
		return UserSummary{}, fmt.Errorf("%w: 无效的章号", ErrBadRequest)
	}
	code := strings.ToLower(strings.TrimSpace(req.Translation))
	if _, ok := d.translationByCode(code); !ok {
		code = "zh-majian"
	}
	now := time.Now()
	ts := now.Format(time.RFC3339)
	today := todayDate(now)
	tx, err := d.sql.BeginTx(ctx, nil)
	if err != nil {
		return UserSummary{}, err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `
		INSERT INTO reading_progress(surah_id, translation_code, first_read_at, last_read_at, read_count)
		VALUES (?,?,?,?,1)
		ON CONFLICT(surah_id) DO UPDATE SET
			translation_code=excluded.translation_code,
			last_read_at=excluded.last_read_at,
			read_count=reading_progress.read_count + 1`, req.SurahID, code, ts, ts)
	if err != nil {
		return UserSummary{}, err
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO reading_activity(day, ayahs, last_at) VALUES (?,?,?)
		ON CONFLICT(day) DO UPDATE SET ayahs=reading_activity.ayahs + excluded.ayahs, last_at=excluded.last_at`,
		today, s.Ayahs, ts)
	if err != nil {
		return UserSummary{}, err
	}
	if err := tx.Commit(); err != nil {
		return UserSummary{}, err
	}
	return d.UserSummary(ctx, now)
}

func (d *DB) computeStreak(ctx context.Context, today string) (int, int, bool, error) {
	rows, err := d.sql.QueryContext(ctx, `SELECT day FROM reading_activity ORDER BY day DESC`)
	if err != nil {
		return 0, 0, false, err
	}
	defer rows.Close()
	days := map[string]bool{}
	for rows.Next() {
		var day string
		if err := rows.Scan(&day); err != nil {
			return 0, 0, false, err
		}
		days[day] = true
	}
	if err := rows.Err(); err != nil {
		return 0, 0, false, err
	}
	t, ok := parseYMD(today)
	if !ok {
		return 0, len(days), false, nil
	}
	todayRead := days[today]
	cur := t
	streak := 0
	if !todayRead {
		cur = t.AddDate(0, 0, -1)
	}
	for days[cur.Format("2006-01-02")] {
		streak++
		cur = cur.AddDate(0, 0, -1)
	}
	return streak, len(days), todayRead, nil
}

// UserSummary 汇总阅读进度、连续天数与收藏数量。
func (d *DB) UserSummary(ctx context.Context, now time.Time) (UserSummary, error) {
	var u UserSummary
	today := todayDate(now)
	u.SurahsTotal = len(d.Surahs())
	if err := d.sql.QueryRowContext(ctx, `SELECT COUNT(*) FROM reading_progress`).Scan(&u.SurahsRead); err != nil {
		return u, err
	}
	if u.SurahsTotal > 0 {
		u.Percent = round1(float64(u.SurahsRead) / float64(u.SurahsTotal) * 100)
	}
	var err error
	u.Streak, u.DaysActive, u.TodayRead, err = d.computeStreak(ctx, today)
	if err != nil {
		return u, err
	}
	_ = d.sql.QueryRowContext(ctx, `SELECT COALESCE(ayahs,0) FROM reading_activity WHERE day=?`, today).Scan(&u.TodayAyahs)
	_ = d.sql.QueryRowContext(ctx, `SELECT COUNT(*) FROM bookmarks`).Scan(&u.Bookmarks)
	_ = d.sql.QueryRowContext(ctx, `SELECT COUNT(*) FROM highlights`).Scan(&u.Highlights)
	_ = d.sql.QueryRowContext(ctx, `SELECT COUNT(*) FROM notes`).Scan(&u.Notes)
	_ = d.sql.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM user_plans up JOIN reading_plans rp ON rp.id = up.plan_id
		WHERE (SELECT COUNT(*) FROM plan_progress pp WHERE pp.plan_id = up.plan_id) < rp.days`).Scan(&u.ActivePlans)

	var lr LastRead
	err = d.sql.QueryRowContext(ctx, `
		SELECT surah_id, translation_code, last_read_at FROM reading_progress
		ORDER BY last_read_at DESC LIMIT 1`).Scan(&lr.SurahID, &lr.Translation, &lr.UpdatedAt)
	if err == nil {
		if s, ok := d.surahByID(lr.SurahID); ok {
			lr.SurahName = s.Name
			lr.Ayah = 1
			lr.Label = s.Name
		}
		u.LastRead = &lr
	} else if !errors.Is(err, sql.ErrNoRows) {
		return u, err
	}
	return u, nil
}

// ---------- 经节标注 ----------

// SurahAnnotations 返回一章内的书签、高亮与笔记。
func (d *DB) SurahAnnotations(ctx context.Context, surahID int) (SurahAnnotations, error) {
	if _, ok := d.surahByID(surahID); !ok {
		return SurahAnnotations{}, ErrBadRequest
	}
	out := SurahAnnotations{Bookmarks: []int{}, Highlights: map[string]string{}, Notes: map[string]NoteItem{}}
	rows, err := d.sql.QueryContext(ctx, `SELECT ayah FROM bookmarks WHERE surah_id=? ORDER BY ayah`, surahID)
	if err != nil {
		return out, err
	}
	for rows.Next() {
		var v int
		if err := rows.Scan(&v); err == nil {
			out.Bookmarks = append(out.Bookmarks, v)
		}
	}
	rows.Close()
	rows, err = d.sql.QueryContext(ctx, `SELECT ayah, color FROM highlights WHERE surah_id=? ORDER BY ayah`, surahID)
	if err != nil {
		return out, err
	}
	for rows.Next() {
		var v int
		var color string
		if err := rows.Scan(&v, &color); err == nil {
			out.Highlights[fmt.Sprintf("%d", v)] = color
		}
	}
	rows.Close()
	rows, err = d.sql.QueryContext(ctx, `SELECT id, ayah, content, updated_at FROM notes WHERE surah_id=? ORDER BY ayah`, surahID)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var it NoteItem
		var v int
		if err := rows.Scan(&it.ID, &v, &it.Content, &it.UpdatedAt); err == nil {
			out.Notes[fmt.Sprintf("%d", v)] = it
		}
	}
	return out, rows.Err()
}

func (d *DB) validateAnnotation(req AnnotationRequest) (int, error) {
	s, ok := d.surahByID(req.SurahID)
	if !ok || req.Ayah < 1 || req.Ayah > s.Ayahs {
		return 0, fmt.Errorf("%w: 无效的经节引用", ErrBadRequest)
	}
	code := strings.ToLower(strings.TrimSpace(req.Translation))
	if code == "" {
		code = "zh-majian"
	}
	t, ok := d.translationByCode(code)
	if !ok {
		return 0, fmt.Errorf("%w: 未知译本", ErrBadRequest)
	}
	return t.ID, nil
}

// SetBookmark 添加或移除书签，返回当前状态。
func (d *DB) SetBookmark(ctx context.Context, req AnnotationRequest) (bool, error) {
	if _, err := d.validateAnnotation(req); err != nil {
		return false, err
	}
	code := strings.ToLower(strings.TrimSpace(req.Translation))
	if code == "" {
		code = "zh-majian"
	}
	if req.Active {
		_, err := d.sql.ExecContext(ctx, `
			INSERT INTO bookmarks(surah_id, ayah, translation_code, created_at) VALUES (?,?,?,?)
			ON CONFLICT(surah_id, ayah) DO UPDATE SET translation_code=excluded.translation_code`,
			req.SurahID, req.Ayah, code, time.Now().Format(time.RFC3339))
		return err == nil, err
	}
	_, err := d.sql.ExecContext(ctx, `DELETE FROM bookmarks WHERE surah_id=? AND ayah=?`, req.SurahID, req.Ayah)
	return false, err
}

// SetHighlight 设置或清除高亮颜色。
func (d *DB) SetHighlight(ctx context.Context, req AnnotationRequest) (string, error) {
	if _, err := d.validateAnnotation(req); err != nil {
		return "", err
	}
	color := strings.ToLower(strings.TrimSpace(req.Color))
	if color == "" {
		_, err := d.sql.ExecContext(ctx, `DELETE FROM highlights WHERE surah_id=? AND ayah=?`, req.SurahID, req.Ayah)
		return "", err
	}
	if !highlightColors[color] {
		return "", fmt.Errorf("%w: 无效的高亮颜色", ErrBadRequest)
	}
	code := strings.ToLower(strings.TrimSpace(req.Translation))
	if code == "" {
		code = "zh-majian"
	}
	_, err := d.sql.ExecContext(ctx, `
		INSERT INTO highlights(surah_id, ayah, color, translation_code, updated_at) VALUES (?,?,?,?,?)
		ON CONFLICT(surah_id, ayah) DO UPDATE SET
			color=excluded.color, translation_code=excluded.translation_code, updated_at=excluded.updated_at`,
		req.SurahID, req.Ayah, color, code, time.Now().Format(time.RFC3339))
	return color, err
}

// SetNote 新增、更新或删除（空内容）一条笔记。
func (d *DB) SetNote(ctx context.Context, req AnnotationRequest) (*NoteItem, error) {
	if _, err := d.validateAnnotation(req); err != nil {
		return nil, err
	}
	content := strings.TrimSpace(req.Content)
	if content == "" {
		_, err := d.sql.ExecContext(ctx, `DELETE FROM notes WHERE surah_id=? AND ayah=?`, req.SurahID, req.Ayah)
		return nil, err
	}
	if utf8.RuneCountInString(content) > 5000 {
		return nil, fmt.Errorf("%w: 笔记过长（最多 5000 字）", ErrBadRequest)
	}
	code := strings.ToLower(strings.TrimSpace(req.Translation))
	if code == "" {
		code = "zh-majian"
	}
	now := time.Now().Format(time.RFC3339)
	_, err := d.sql.ExecContext(ctx, `
		INSERT INTO notes(surah_id, ayah, translation_code, content, created_at, updated_at) VALUES (?,?,?,?,?,?)
		ON CONFLICT(surah_id, ayah) DO UPDATE SET
			content=excluded.content, translation_code=excluded.translation_code, updated_at=excluded.updated_at`,
		req.SurahID, req.Ayah, code, content, now, now)
	if err != nil {
		return nil, err
	}
	var it NoteItem
	err = d.sql.QueryRowContext(ctx, `SELECT id, content, updated_at FROM notes WHERE surah_id=? AND ayah=?`,
		req.SurahID, req.Ayah).Scan(&it.ID, &it.Content, &it.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &it, nil
}

// ---------- 收藏/高亮/笔记列表 ----------

func (d *DB) makeLibraryItem(ctx context.Context, surahID, ayah int, code, createdAt, updatedAt string) LibraryItem {
	s, _ := d.surahByID(surahID)
	tid, ok := d.translationID(code)
	if !ok {
		tid = 1
	}
	it := LibraryItem{
		SurahID: surahID, SurahName: s.Name, Ayah: ayah, Translation: code,
		Ref:       fmt.Sprintf("%d:%d", surahID, ayah),
		Label:     formatAyahLabel(s, ayah, ayah),
		Text:      d.ayahText(ctx, tid, surahID, ayah),
		CreatedAt: createdAt, UpdatedAt: updatedAt,
	}
	return it
}

// Library 返回全部书签、高亮与笔记。
func (d *DB) Library(ctx context.Context) (Library, error) {
	out := Library{Bookmarks: []LibraryItem{}, Highlights: []LibraryItem{}, Notes: []LibraryItem{}}

	rows, err := d.sql.QueryContext(ctx, `
		SELECT surah_id, ayah, translation_code, created_at FROM bookmarks
		ORDER BY created_at DESC, surah_id, ayah`)
	if err != nil {
		return out, err
	}
	for rows.Next() {
		var s, a int
		var code, created string
		if err := rows.Scan(&s, &a, &code, &created); err == nil {
			out.Bookmarks = append(out.Bookmarks, d.makeLibraryItem(ctx, s, a, code, created, ""))
		}
	}
	rows.Close()

	rows, err = d.sql.QueryContext(ctx, `
		SELECT surah_id, ayah, translation_code, color, updated_at FROM highlights
		ORDER BY updated_at DESC, surah_id, ayah`)
	if err != nil {
		return out, err
	}
	for rows.Next() {
		var s, a int
		var code, color, updated string
		if err := rows.Scan(&s, &a, &code, &color, &updated); err == nil {
			it := d.makeLibraryItem(ctx, s, a, code, "", updated)
			it.Color = color
			out.Highlights = append(out.Highlights, it)
		}
	}
	rows.Close()

	rows, err = d.sql.QueryContext(ctx, `
		SELECT id, surah_id, ayah, translation_code, content, created_at, updated_at FROM notes
		ORDER BY updated_at DESC, id DESC`)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var it LibraryItem
		var id int64
		var code, content, created, updated string
		if err := rows.Scan(&id, &it.SurahID, &it.Ayah, &code, &content, &created, &updated); err == nil {
			it = d.makeLibraryItem(ctx, it.SurahID, it.Ayah, code, created, updated)
			it.ID, it.Content = id, content
			out.Notes = append(out.Notes, it)
		}
	}
	return out, rows.Err()
}

// ExportMarkdown 把用户的笔记、书签与高亮导出为 Markdown 文本。
func (d *DB) ExportMarkdown(ctx context.Context) (string, error) {
	lib, err := d.Library(ctx)
	if err != nil {
		return "", err
	}
	now := time.Now()
	var sb strings.Builder
	sb.WriteString("# 明灯 · 我的读经笔记\n\n")
	sb.WriteString(fmt.Sprintf("> 导出时间：%s\n\n", now.Format("2006年1月2日 15:04")))
	sb.WriteString(fmt.Sprintf("共 %d 条笔记 · %d 个书签 · %d 处高亮\n\n", len(lib.Notes), len(lib.Bookmarks), len(lib.Highlights)))

	sb.WriteString("## 一、笔记\n\n")
	if len(lib.Notes) == 0 {
		sb.WriteString("_暂无笔记_\n\n")
	}
	for _, n := range lib.Notes {
		sb.WriteString(fmt.Sprintf("### %s\n\n", n.Label))
		if n.Text != "" {
			sb.WriteString(fmt.Sprintf("> %s\n\n", n.Text))
		}
		sb.WriteString(n.Content + "\n\n")
		sb.WriteString(fmt.Sprintf("<sub>更新于 %s</sub>\n\n---\n\n", formatExportTime(n.UpdatedAt)))
	}

	sb.WriteString("## 二、高亮经文\n\n")
	if len(lib.Highlights) == 0 {
		sb.WriteString("_暂无高亮_\n\n")
	}
	for _, h := range lib.Highlights {
		sb.WriteString(fmt.Sprintf("- **%s**（%s）  \n  %s\n", h.Label, colorNameZH(h.Color), h.Text))
	}
	sb.WriteString("\n")

	sb.WriteString("## 三、书签\n\n")
	if len(lib.Bookmarks) == 0 {
		sb.WriteString("_暂无书签_\n\n")
	}
	for _, b := range lib.Bookmarks {
		sb.WriteString(fmt.Sprintf("- **%s**  \n  %s\n", b.Label, b.Text))
	}
	sb.WriteString("\n---\n\n")
	sb.WriteString("_由「明灯 · 中文古兰经研读」导出。译文主要采用马坚译本。_\n")
	return sb.String(), nil
}

func colorNameZH(c string) string {
	switch c {
	case "gold":
		return "金黄"
	case "rose":
		return "玫瑰"
	case "sage":
		return "鼠尾草绿"
	case "sky":
		return "天蓝"
	case "violet":
		return "紫罗兰"
	default:
		return "高亮"
	}
}

func formatExportTime(ts string) string {
	if t, err := time.Parse(time.RFC3339, ts); err == nil {
		return t.Local().Format("2006-01-02 15:04")
	}
	return ts
}
