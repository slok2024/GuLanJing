package database

// AppInfo 是数据库 meta 表中的应用元信息。
type AppInfo struct {
	Name          string `json:"name"`
	Version       string `json:"version"`
	DataVersion   string `json:"data_version"`
	BuiltAt       string `json:"built_at"`
	SchemaVersion int    `json:"schema_version"`
}

// Translation 描述一个译本（中文译本或阿拉伯文原文）。
type Translation struct {
	ID          int    `json:"-"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	Short       string `json:"short"`
	Language    string `json:"language"`
	Lang        string `json:"lang"`
	Direction   string `json:"direction"` // ltr | rtl
	Year        int    `json:"year"`
	License     string `json:"license"`
	LicenseNote string `json:"license_note"`
	Source      string `json:"source"`
	SourceURL   string `json:"source_url"`
	Attribution string `json:"attribution,omitempty"`
	Sort        int    `json:"-"`
	VerseCount  int    `json:"verse_count"`
	IsDefault   bool   `json:"is_default"`
	Searchable  bool   `json:"searchable"`
}

// Surah 是一章（苏拉）的完整信息，同时用于简介与导读。
type Surah struct {
	ID           int    `json:"id"`
	Code         string `json:"code"`
	Name         string `json:"name"`
	NameAR       string `json:"name_ar"`
	Roman        string `json:"roman"`
	En           string `json:"en"`
	Revelation   string `json:"revelation"` // meccan | medinan
	Ayahs        int    `json:"ayahs"`
	Words        int    `json:"words"`
	Intro        string `json:"intro"`
	KeyAyahRef   string `json:"key_ayah_ref"`
	KeyAyahText  string `json:"key_ayah_text"`
	StartJuz     int    `json:"start_juz"`
	EndJuz       int    `json:"end_juz"`
}

// SurahLight 是嵌入其他返回值时的精简章信息。
type SurahLight struct {
	ID         int    `json:"id"`
	Code       string `json:"code"`
	Name       string `json:"name"`
	NameAR     string `json:"name_ar"`
	Roman      string `json:"roman"`
	En         string `json:"en"`
	Revelation string `json:"revelation"`
	Ayahs      int    `json:"ayahs"`
}

// Source 描述数据来源与许可。
type Source struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	URL     string `json:"url"`
	License string `json:"license"`
	Usage   string `json:"usage"`
	Note    string `json:"note"`
}

// Stats 是数据库内容统计。
type Stats struct {
	Surahs       int `json:"surahs"`
	Ayahs        int `json:"ayahs"`
	ZhVerses     int `json:"zh_verses"`
	Translations int `json:"translations"`
	Juz          int `json:"juz"`
	Sajdas       int `json:"sajdas"`
	Encyclopedia int `json:"encyclopedia"`
	Topics       int `json:"topics"`
	Plans        int `json:"plans"`
	DailyAyahs   int `json:"daily_ayahs"`
	AllVerses    int `json:"all_verses"`
}

// DailyAyah 是“今日经文”。
type DailyAyah struct {
	Date      string `json:"date"`
	DateLabel string `json:"date_label"`
	SurahID   int    `json:"surah_id"`
	SurahCode string `json:"surah_code"`
	SurahName string `json:"surah_name"`
	AyahStart int    `json:"ayah_start"`
	AyahEnd   int    `json:"ayah_end"`
	Ref       string `json:"ref"`
	Text      string `json:"text"`
	Note      string `json:"note"`
}

// LastRead 记录最近阅读位置。
type LastRead struct {
	SurahID    int    `json:"surah_id"`
	SurahName  string `json:"surah_name"`
	Ayah       int    `json:"ayah"`
	Translation string `json:"translation"`
	UpdatedAt  string `json:"updated_at"`
	Label      string `json:"label"`
}

// UserSummary 是阅读统计摘要。
type UserSummary struct {
	SurahsRead  int       `json:"surahs_read"`
	SurahsTotal int       `json:"surahs_total"`
	Percent     float64   `json:"percent"`
	Streak      int       `json:"streak"`
	TodayRead   bool      `json:"today_read"`
	TodayAyahs  int       `json:"today_ayahs"`
	DaysActive  int       `json:"days_active"`
	Bookmarks   int       `json:"bookmarks"`
	Highlights  int       `json:"highlights"`
	Notes       int       `json:"notes"`
	ActivePlans int       `json:"active_plans"`
	LastRead    *LastRead `json:"last_read"`
}

// Bootstrap 是前端启动时一次性获取的聚合数据。
type Bootstrap struct {
	App          AppInfo       `json:"app"`
	Stats        Stats         `json:"stats"`
	Translations []Translation `json:"translations"`
	Surahs       []Surah       `json:"surahs"`
	JuzList      []JuzInfo     `json:"juzs"`
	Sources      []Source      `json:"sources"`
	Daily        DailyAyah     `json:"daily"`
	User         UserSummary   `json:"user"`
}

// JuzInfo 是一卷（Juz）的起止信息。
type JuzInfo struct {
	ID         int    `json:"id"`
	StartSurah int    `json:"start_surah"`
	StartAyah  int    `json:"start_ayah"`
	EndSurah   int    `json:"end_surah"`
	EndAyah    int    `json:"end_ayah"`
	Ayahs      int    `json:"ayahs"`
	Label      string `json:"label"`
}

// SurahDetail 是章详情（含关键节）。
type SurahDetail struct {
	Surah
	Basmala bool `json:"basmala"`
}

// AyahRef 指向前后章。
type AyahRef struct {
	SurahID int    `json:"surah_id"`
	Ayah    int    `json:"ayah"`
	Label   string `json:"label"`
}

// PassageVerse 是一章中的一节。
type PassageVerse struct {
	Ayah int    `json:"a"`
	Text string `json:"text"`
}

// PassageVersion 是一个译本在某一章中的全部经文。
type PassageVersion struct {
	Code      string         `json:"code"`
	Name      string         `json:"name"`
	Short     string         `json:"short"`
	Lang      string         `json:"lang"`
	Dir       string         `json:"dir"`
	Available bool           `json:"available"`
	Verses    []PassageVerse `json:"verses"`
}

// Passage 是读经接口的返回值。
type Passage struct {
	Surah       SurahLight       `json:"surah"`
	Prev        *AyahRef         `json:"prev"`
	Next        *AyahRef         `json:"next"`
	Juz         int              `json:"juz"`
	Versions    []PassageVersion `json:"versions"`
}

// ScriptureRef 是带经文文本的引用，用于百科、主题、每日金句等。
type ScriptureRef struct {
	Ref       string `json:"ref"`
	Label     string `json:"label"`
	SurahID   int    `json:"surah_id"`
	SurahCode string `json:"surah_code"`
	SurahName string `json:"surah_name"`
	Ayah      int    `json:"ayah"`
	EndAyah   int    `json:"end_ayah"`
	Text      string `json:"text"`
}

// EncyclopediaEntry 是百科词条。
type EncyclopediaEntry struct {
	ID       int    `json:"-"`
	Slug     string `json:"slug"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Summary  string `json:"summary"`
}

// EncyclopediaCategory 是百科分类及词条数。
type EncyclopediaCategory struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// EncyclopediaList 是百科列表页数据。
type EncyclopediaList struct {
	Categories []EncyclopediaCategory `json:"categories"`
	Entries    []EncyclopediaEntry    `json:"entries"`
}

// EncyclopediaLink 是相关词条的轻量引用。
type EncyclopediaLink struct {
	Slug     string `json:"slug"`
	Name     string `json:"name"`
	Category string `json:"category"`
}

// EncyclopediaDetail 是词条详情。
type EncyclopediaDetail struct {
	EncyclopediaEntry
	Related []EncyclopediaLink `json:"related"`
}

// TopicSummary 是主题列表项。
type TopicSummary struct {
	Slug        string       `json:"slug"`
	Name        string       `json:"name"`
	Description string       `json:"description"`
	Tone        string       `json:"tone"`
	Count       int          `json:"count"`
	Preview     ScriptureRef `json:"preview"`
}

// TopicDetail 是主题详情。
type TopicDetail struct {
	Slug        string         `json:"slug"`
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Tone        string         `json:"tone"`
	Count       int            `json:"count"`
	Ayahs       []ScriptureRef `json:"ayahs"`
}

// PlanSummary 是读经计划的概要及用户进度。
type PlanSummary struct {
	ID            string  `json:"id"`
	Title         string  `json:"title"`
	Subtitle      string  `json:"subtitle"`
	Description   string  `json:"description"`
	Days          int     `json:"days"`
	Tag           string  `json:"tag"`
	Tone          string  `json:"tone"`
	Started       bool    `json:"started"`
	StartDate     string  `json:"start_date,omitempty"`
	CompletedDays int     `json:"completed_days"`
	TodayDay      int     `json:"today_day"`
	Percent       float64 `json:"percent"`
	Finished      bool    `json:"finished"`
	TodayDone     bool    `json:"today_done"`
	TodayTitle    string  `json:"today_title"`
}

// PlanReading 是某一天的一段连续经文阅读。
type PlanReading struct {
	SurahID   int    `json:"surah_id"`
	SurahName string `json:"surah_name"`
	StartAyah int    `json:"start_ayah"`
	EndAyah   int    `json:"end_ayah"`
	Label     string `json:"label"`
}

// PlanDay 是计划中的一天。
type PlanDay struct {
	Day      int           `json:"day"`
	Title    string        `json:"title"`
	Readings []PlanReading `json:"readings"`
	Done     bool          `json:"done"`
	IsToday  bool          `json:"is_today"`
}

// PlanDetail 是读经计划详情。
type PlanDetail struct {
	PlanSummary
	Schedule []PlanDay `json:"schedule"`
}

// PlanProgressRequest 是标记计划进度时的请求。
type PlanProgressRequest struct {
	Day  int  `json:"day"`
	Done bool `json:"done"`
}

// PlanStartRequest 是开始计划时的请求。
type PlanStartRequest struct {
	Restart bool `json:"restart"`
}

// NoteItem 是某节经文的笔记（按节索引）。
type NoteItem struct {
	ID        int64  `json:"id"`
	Content   string `json:"content"`
	UpdatedAt string `json:"updated_at"`
}

// SurahAnnotations 是某章的用户标注。
type SurahAnnotations struct {
	Bookmarks  []int               `json:"bookmarks"`
	Highlights map[string]string   `json:"highlights"`
	Notes      map[string]NoteItem `json:"notes"`
}

// LibraryItem 是收藏/高亮/笔记列表中的一条。
type LibraryItem struct {
	ID          int64  `json:"id,omitempty"`
	SurahID     int    `json:"surah_id"`
	SurahName   string `json:"surah_name"`
	Ayah        int    `json:"ayah"`
	Ref         string `json:"ref"`
	Label       string `json:"label"`
	Text        string `json:"text"`
	Translation string `json:"translation"`
	Color       string `json:"color,omitempty"`
	Content     string `json:"content,omitempty"`
	CreatedAt   string `json:"created_at,omitempty"`
	UpdatedAt   string `json:"updated_at,omitempty"`
}

// Library 是“我的收藏与笔记”聚合。
type Library struct {
	Bookmarks  []LibraryItem `json:"bookmarks"`
	Highlights []LibraryItem `json:"highlights"`
	Notes      []LibraryItem `json:"notes"`
}

// AnnotationRequest 是新增/修改标注的统一请求体。
type AnnotationRequest struct {
	SurahID     int    `json:"surah_id"`
	Ayah        int    `json:"ayah"`
	Translation string `json:"translation"`
	Active      bool   `json:"active,omitempty"`
	Color       string `json:"color,omitempty"`
	Content     string `json:"content,omitempty"`
}

// ReadingProgressRequest 是记录阅读进度的请求体。
type ReadingProgressRequest struct {
	SurahID     int    `json:"surah_id"`
	Translation string `json:"translation"`
}

// SearchGroup 是查询解析后的一组 AND 条件（组间为 OR）。
type SearchGroup struct {
	Must []string `json:"must"`
	Not  []string `json:"not"`
}

// ParsedQuery 是解析后的搜索表达式。
type ParsedQuery struct {
	Raw    string        `json:"raw"`
	Groups []SearchGroup `json:"groups"`
}

// ResolvedRef 是章/节引用的解析结果。
type ResolvedRef struct {
	Query     string `json:"query"`
	Kind      string `json:"kind"` // ayah | surah
	SurahID   int    `json:"surah_id"`
	SurahCode string `json:"surah_code"`
	SurahName string `json:"surah_name"`
	Ayah      int    `json:"ayah"`
	EndAyah   int    `json:"end_ayah"`
	Label     string `json:"label"`
	Ref       string `json:"ref"`
}

// SearchHit 是单条搜索结果。
type SearchHit struct {
	SurahID      int     `json:"surah_id"`
	SurahName    string  `json:"surah_name"`
	Ayah         int     `json:"ayah"`
	Ref          string  `json:"ref"`
	ShortRef     string  `json:"short_ref"`
	Text         string  `json:"text"`
	VersionCode  string  `json:"version_code"`
	VersionShort string  `json:"version_short"`
	Juz          int     `json:"juz"`
	Score        float64 `json:"score"`
}

// SearchResponse 是搜索接口返回值。
type SearchResponse struct {
	Query     string       `json:"query"`
	Version   string       `json:"version"`
	Total     int          `json:"total"`
	TookMS    float64      `json:"took_ms"`
	Limit     int          `json:"limit"`
	Offset    int          `json:"offset"`
	Parsed    ParsedQuery  `json:"parsed"`
	Reference *ResolvedRef `json:"reference,omitempty"`
	Results   []SearchHit  `json:"results"`
	Truncated bool         `json:"truncated,omitempty"`
}

// SearchHistoryItem 是搜索历史项。
type SearchHistoryItem struct {
	Query     string  `json:"query"`
	Scope     string  `json:"scope"`
	Results   int     `json:"results"`
	TookMS    float64 `json:"took_ms"`
	CreatedAt string  `json:"created_at"`
}

// RandomAyah 是随机经文。
type RandomAyah struct {
	ScriptureRef
}

// SystemInfo 是“关于/系统”页所需的运行信息。
type SystemInfo struct {
	App           AppInfo        `json:"app"`
	Stats         Stats          `json:"stats"`
	GoVersion     string         `json:"go_version"`
	OS            string         `json:"os"`
	Arch          string         `json:"arch"`
	NumCPU        int            `json:"num_cpu"`
	DBPath        string         `json:"db_path"`
	DBSize        int64          `json:"db_size"`
	DBPages       int            `json:"db_pages"`
	DBPageSize    int            `json:"db_page_size"`
	DBJournalMode string         `json:"db_journal_mode"`
	Integrity     string         `json:"integrity"`
	UptimeSeconds int64          `json:"uptime_seconds"`
	Translations  []Translation  `json:"translations"`
	Sources       []Source       `json:"sources"`
	Backups       []BackupItem   `json:"backups"`
	DataCounts    map[string]int `json:"data_counts"`
}

// BackupItem 是已存在的备份文件信息。
type BackupItem struct {
	Name      string `json:"name"`
	Size      int64  `json:"size"`
	CreatedAt string `json:"created_at"`
}

// BackupResult 是数据库备份结果。
type BackupResult struct {
	Path      string  `json:"path"`
	Name      string  `json:"name"`
	Size      int64   `json:"size"`
	ElapsedMS float64 `json:"elapsed_ms"`
	CreatedAt string  `json:"created_at"`
}
