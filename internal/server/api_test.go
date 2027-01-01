package server

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"mingdeng/internal/database"
)

type testClient struct {
	t    *testing.T
	base string
	hc   *http.Client
}

func (c *testClient) do(method, path string, body any, headers map[string]string) (int, http.Header, []byte) {
	c.t.Helper()
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			c.t.Fatalf("marshal body: %v", err)
		}
		rdr = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, c.base+path, rdr)
	if err != nil {
		c.t.Fatalf("new request: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		c.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		c.t.Fatalf("read body: %v", err)
	}
	return resp.StatusCode, resp.Header, data
}

func (c *testClient) mustJSON(method, path string, body any, out any) {
	c.t.Helper()
	status, _, data := c.do(method, path, body, nil)
	if status != http.StatusOK {
		c.t.Fatalf("%s %s => HTTP %d: %s", method, path, status, string(data))
	}
	if out != nil {
		if err := json.Unmarshal(data, out); err != nil {
			c.t.Fatalf("%s %s decode: %v\n%s", method, path, err, string(data))
		}
	}
}

// setupTestServer 把真实 quran.db 复制到临时目录后启动服务，避免测试污染用户数据。
func setupTestServer(t *testing.T) (*testClient, *database.DB) {
	t.Helper()
	src := filepath.Join("..", "..", "quran.db")
	if _, err := os.Stat(src); err != nil {
		t.Skipf("quran.db 不存在，跳过集成测试：%v", err)
	}
	webDir := filepath.Join("..", "..", "web")
	if _, err := os.Stat(filepath.Join(webDir, "index.html")); err != nil {
		t.Skipf("web 目录不存在，跳过集成测试：%v", err)
	}
	dst := filepath.Join(t.TempDir(), "quran.db")
	in, err := os.Open(src)
	if err != nil {
		t.Fatalf("open source db: %v", err)
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		t.Fatalf("create temp db: %v", err)
	}
	if _, err := io.Copy(out, in); err != nil {
		t.Fatalf("copy db: %v", err)
	}
	if err := out.Close(); err != nil {
		t.Fatalf("close temp db: %v", err)
	}
	// 清空可能存在的用户数据，保证断言稳定
	db, err := database.Open(dst)
	if err != nil {
		t.Fatalf("open temp db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	for _, table := range []string{"bookmarks", "highlights", "notes", "user_plans", "plan_progress", "reading_progress", "reading_activity", "search_history"} {
		if _, err := db.SQL().Exec("DELETE FROM " + table); err != nil {
			t.Fatalf("clean %s: %v", table, err)
		}
	}
	assets := os.DirFS(webDir)
	srv := New(db, Options{Assets: assets})
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	return &testClient{t: t, base: ts.URL, hc: &http.Client{Timeout: 30 * time.Second}}, db
}

func TestStaticAndSecurityHeaders(t *testing.T) {
	c, _ := setupTestServer(t)
	status, hdr, body := c.do(http.MethodGet, "/", nil, nil)
	if status != 200 || !strings.Contains(string(body), "明灯") || !strings.Contains(string(body), `id="appBoot"`) {
		t.Fatalf("index.html 异常: status=%d len=%d", status, len(body))
	}
	if csp := hdr.Get("Content-Security-Policy"); !strings.Contains(csp, "script-src 'self'") || !strings.Contains(csp, "object-src 'none'") {
		t.Fatalf("CSP 响应头缺失或不完整: %q", csp)
	}
	etag := hdr.Get("ETag")
	if etag == "" {
		t.Fatal("静态资源缺少 ETag")
	}
	status, _, js := c.do(http.MethodGet, "/js/app.js", nil, nil)
	if status != 200 || !strings.Contains(string(js), "core.js") {
		t.Fatalf("app.js 异常: status=%d body=%q", status, string(js[:min(len(js), 80)]))
	}
	// 条件请求 304
	status, _, _ = c.do(http.MethodGet, "/css/app.css", nil, map[string]string{"If-None-Match": etag})
	if status != http.StatusNotModified {
		// 用 css 自身的 ETag 验证协商缓存
		_, h2, _ := c.do(http.MethodGet, "/css/app.css", nil, nil)
		status, _, _ = c.do(http.MethodGet, "/css/app.css", nil, map[string]string{"If-None-Match": h2.Get("ETag")})
	}
	if status != http.StatusNotModified {
		t.Fatalf("静态资源条件请求应返回 304，实际 %d", status)
	}
	// 未知接口返回 JSON 404
	status, hdr, body = c.do(http.MethodGet, "/api/v1/nope", nil, nil)
	if status != 404 || !strings.Contains(hdr.Get("Content-Type"), "application/json") || !strings.Contains(string(body), "接口不存在") {
		t.Fatalf("未知 API 应返回 JSON 404，实际 %d %s", status, string(body))
	}
	// 跨站写请求被拒绝
	status, _, _ = c.do(http.MethodPost, "/api/v1/bookmarks", map[string]any{"surah_id": 2, "ayah": 255, "active": true}, map[string]string{"Origin": "https://evil.example"})
	if status != http.StatusForbidden {
		t.Fatalf("跨站 Origin 应被拒绝（403），实际 %d", status)
	}
}

func TestBootstrapAndPassage(t *testing.T) {
	c, _ := setupTestServer(t)
	var boot database.Bootstrap
	c.mustJSON("GET", "/api/v1/bootstrap", nil, &boot)
	s := boot.Stats
	if s.Surahs != 114 || s.Ayahs != 6236 || s.ZhVerses != 31168 || s.Translations != 6 || s.Juz != 30 || s.Sajdas != 15 || s.Encyclopedia != 36 || s.Topics != 15 || s.Plans != 7 || s.DailyAyahs != 31 {
		t.Fatalf("统计不符合预期: %+v", s)
	}
	if len(boot.Surahs) != 114 || boot.Surahs[1].Name != "黄牛章" || boot.Surahs[1].Ayahs != 286 || boot.Surahs[1].KeyAyahText == "" {
		t.Fatalf("章元数据异常: %+v", boot.Surahs[1])
	}
	if boot.Surahs[0].Revelation != "meccan" || boot.Surahs[1].Revelation != "medinan" {
		t.Fatalf("启示时期标注异常")
	}
	if len(boot.JuzList) != 30 || boot.JuzList[0].Ayahs == 0 {
		t.Fatalf("卷索引异常: %+v", boot.JuzList)
	}
	if len(boot.Translations) != 6 || !boot.Translations[0].IsDefault || boot.Translations[0].Code != "zh-majian" {
		t.Fatalf("译本列表异常: %+v", boot.Translations)
	}
	if boot.Daily.Text == "" || boot.Daily.Ref == "" || len(boot.Sources) < 4 {
		t.Fatalf("每日经文或数据来源缺失")
	}

	start := time.Now()
	var p database.Passage
	c.mustJSON("GET", "/api/v1/passage?surah=2&versions=zh-majian,zh-mazhonggang,ar-uthmani", nil, &p)
	elapsed := time.Since(start)
	t.Logf("3 译本章查询耗时: %v", elapsed)
	if elapsed > 2*time.Second {
		t.Fatalf("章查询过慢: %v", elapsed)
	}
	if p.Surah.Name != "黄牛章" || p.Surah.Ayahs != 286 || len(p.Versions) != 3 {
		t.Fatalf("章基础信息异常: %+v", p.Surah)
	}
	for _, v := range p.Versions {
		if !v.Available || len(v.Verses) != 286 {
			t.Fatalf("译本 %s 的黄牛章应有 286 节，实际 %d", v.Code, len(v.Verses))
		}
	}
	mj255 := p.Versions[0].Verses[254]
	if !strings.Contains(mj255.Text, "真主，除他外绝无应受崇拜") || !strings.Contains(mj255.Text, "维护万物") {
		t.Fatalf("马坚译本 2:255 文本不正确: %q", mj255.Text)
	}
	if mj255.Ayah != 255 {
		t.Fatalf("经节号异常: %d", mj255.Ayah)
	}
	arText := p.Versions[2].Verses[254].Text
	if len([]rune(arText)) < 100 || strings.ContainsFunc(arText, func(r rune) bool { return r >= 0x4E00 && r <= 0x9FFF }) {
		t.Fatalf("阿文乌斯曼体 2:255 异常: %q", arText)
	}
	if p.Versions[2].Dir != "rtl" {
		t.Fatalf("阿文译本方向应为 rtl")
	}
	if p.Prev == nil || p.Prev.SurahID != 1 || p.Next == nil || p.Next.SurahID != 3 {
		t.Fatalf("上一章/下一章导航异常")
	}
	if p.Juz < 1 || p.Juz > 3 {
		t.Fatalf("黄牛章起始卷号异常: %d", p.Juz)
	}
	// 边界：开端章上一章为空，人类章下一章为空
	var g1 database.Passage
	c.mustJSON("GET", "/api/v1/passage?surah=1&versions=zh-majian,ar-uthmani", nil, &g1)
	if g1.Prev != nil || g1.Next == nil || g1.Next.SurahID != 2 {
		t.Fatalf("开端章边界导航异常")
	}
	if len(g1.Versions[0].Verses) != 7 {
		t.Fatalf("开端章应有 7 节")
	}
	var nas database.Passage
	c.mustJSON("GET", "/api/v1/passage?surah=114&versions=zh-majian", nil, &nas)
	if nas.Next != nil || nas.Prev == nil || nas.Prev.SurahID != 113 {
		t.Fatalf("人类章边界导航异常")
	}
	// 错误处理
	if status, _, _ := c.do("GET", "/api/v1/passage?surah=115&versions=zh-majian", nil, nil); status != 400 {
		t.Fatalf("非法章号应返回 400，实际 %d", status)
	}
	if status, _, _ := c.do("GET", "/api/v1/surahs/999", nil, nil); status != 404 {
		t.Fatalf("不存在的章应返回 404，实际 %d", status)
	}
}

func TestSearch(t *testing.T) {
	c, _ := setupTestServer(t)
	type tc struct {
		name      string
		query     string
		wantMin   int
		wantExact int
		check     func(t *testing.T, r database.SearchResponse)
	}
	// 2:255 马坚译文包含「真主」「宝座」「瞌睡」
	cases := []tc{
		{"两字词真主 LIKE", "q=" + url.QueryEscape("真主") + "&version=zh-majian", 500, 0, func(t *testing.T, r database.SearchResponse) {
			if len(r.Results) == 0 || !strings.Contains(r.Results[0].Text, "真主") {
				t.Fatalf("真主 首条结果异常: %+v", r.Results)
			}
		}},
		{"四字短语 FTS", "q=" + url.QueryEscape("维护万物") + "&version=zh-majian", 1, 0, func(t *testing.T, r database.SearchResponse) {
			found := false
			for _, h := range r.Results {
				if h.SurahID == 2 && h.Ayah == 255 {
					found = true
				}
			}
			if !found {
				t.Fatalf("FTS 短语检索未命中 2:255")
			}
		}},
		{"OR 语法", "q=" + url.QueryEscape("坚忍 OR 感谢") + "&version=zh-majian", 30, 0, func(t *testing.T, r database.SearchResponse) {
			if len(r.Parsed.Groups) != 2 {
				t.Fatalf("OR 应解析为 2 组: %+v", r.Parsed)
			}
		}},
		{"排除语法", "q=" + url.QueryEscape("真主 -瞌睡") + "&version=zh-majian&limit=50", 500, 0, func(t *testing.T, r database.SearchResponse) {
			for _, h := range r.Results {
				if strings.Contains(h.Text, "瞌睡") {
					t.Fatalf("排除词未生效: %+v", h)
				}
			}
		}},
		{"按章过滤", "q=" + url.QueryEscape("真主") + "&version=zh-majian&surah=1", 1, 0, func(t *testing.T, r database.SearchResponse) {
			if r.Total < 1 {
				t.Fatalf("开端章应含真主")
			}
			for _, h := range r.Results {
				if h.SurahID != 1 {
					t.Fatalf("章过滤未生效: %+v", h)
				}
			}
		}},
		{"按启示时期过滤", "q=" + url.QueryEscape("真主") + "&version=zh-majian&revelation=meccan&limit=30", 50, 0, nil},
		{"多译本 all", "q=" + url.QueryEscape("安拉") + "&version=all&limit=40", 10, 0, func(t *testing.T, r database.SearchResponse) {
			vers := map[string]bool{}
			for _, h := range r.Results {
				vers[h.VersionCode] = true
			}
			if vers["zh-majian"] {
				t.Fatalf("马坚译本不使用「安拉」，all 不应包含其结果")
			}
			if len(vers) < 1 {
				t.Fatalf("all 未返回任何结果")
			}
		}},
		{"直接引用", "q=2%3A255&version=zh-majian", 0, 0, func(t *testing.T, r database.SearchResponse) {
			if r.Reference == nil || r.Reference.SurahID != 2 || r.Reference.Ayah != 255 {
				t.Fatalf("直接引用解析异常: %+v", r.Reference)
			}
		}},
	}
	for _, cc := range cases {
		t.Run(cc.name, func(t *testing.T) {
			start := time.Now()
			var r database.SearchResponse
			c.mustJSON("GET", "/api/v1/search?"+cc.query, nil, &r)
			elapsed := time.Since(start)
			t.Logf("%s: total=%d 返回=%d 耗时(HTTP)=%v 服务端=%0.2fms", cc.name, r.Total, len(r.Results), elapsed, r.TookMS)
			if r.Total < cc.wantMin {
				t.Fatalf("total=%d < %d", r.Total, cc.wantMin)
			}
			if cc.wantExact > 0 && r.Total != cc.wantExact {
				t.Fatalf("total=%d 期望 %d", r.Total, cc.wantExact)
			}
			if elapsed > 3*time.Second {
				t.Fatalf("搜索耗时过长: %v", elapsed)
			}
			if cc.check != nil {
				cc.check(t, r)
			}
		})
	}
	// all 的结果数应多于任一单一译本（安拉 一词在多个译本中出现）
	var rSingle database.SearchResponse
	c.mustJSON("GET", "/api/v1/search?q="+url.QueryEscape("安拉")+"&version=zh-mazhonggang&limit=1", nil, &rSingle)
	var rMulti database.SearchResponse
	c.mustJSON("GET", "/api/v1/search?q="+url.QueryEscape("安拉")+"&version=all&limit=1", nil, &rMulti)
	if rMulti.Total <= rSingle.Total {
		t.Fatalf("all 覆盖多个译本，结果应更多: %d vs %d", rMulti.Total, rSingle.Total)
	}
	// 排除语法确实减少了结果
	var rAll, rEx database.SearchResponse
	c.mustJSON("GET", "/api/v1/search?q="+url.QueryEscape("真主")+"&version=zh-majian&limit=1", nil, &rAll)
	c.mustJSON("GET", "/api/v1/search?q="+url.QueryEscape("真主 -瞌睡")+"&version=zh-majian&limit=1", nil, &rEx)
	if rEx.Total >= rAll.Total {
		t.Fatalf("排除语法未减少结果: %d vs %d", rEx.Total, rAll.Total)
	}
	// 分页
	var r1, r2 database.SearchResponse
	c.mustJSON("GET", "/api/v1/search?q="+url.QueryEscape("真主")+"&version=zh-majian&limit=10&offset=0", nil, &r1)
	c.mustJSON("GET", "/api/v1/search?q="+url.QueryEscape("真主")+"&version=zh-majian&limit=10&offset=10", nil, &r2)
	if len(r1.Results) != 10 || len(r2.Results) != 10 || r1.Results[0].Ref == r2.Results[0].Ref {
		t.Fatalf("分页结果异常: page1[0]=%s page2[0]=%s", r1.Results[0].Ref, r2.Results[0].Ref)
	}
	// 非法参数
	if status, _, _ := c.do("GET", "/api/v1/search?q=", nil, nil); status != 400 {
		t.Fatalf("空查询应返回 400，实际 %d", status)
	}
	if status, _, _ := c.do("GET", "/api/v1/search?q=love&version=kjv", nil, nil); status != 400 {
		t.Fatalf("不支持搜索的译本应返回 400，实际 %d", status)
	}
	// 搜索历史
	var hist struct {
		Items []database.SearchHistoryItem `json:"items"`
	}
	c.mustJSON("GET", "/api/v1/search/history?limit=5", nil, &hist)
	if len(hist.Items) == 0 {
		t.Fatalf("搜索后应记录历史")
	}
	c.mustJSON("DELETE", "/api/v1/search/history", nil, nil)
	c.mustJSON("GET", "/api/v1/search/history", nil, &hist)
	if len(hist.Items) != 0 {
		t.Fatalf("搜索历史清除失败")
	}
}

func TestResolve(t *testing.T) {
	c, _ := setupTestServer(t)
	for q, want := range map[string]string{
		"2:255":            "黄牛章 255",
		"2:255-258":        "黄牛章 255–258",
		"黄牛 255":           "黄牛章 255",
		"黄牛章255":           "黄牛章 255",
		"山洞":               "山洞章",
		"al-kahf":          "山洞章",
		"第2章255节":          "黄牛章 255",
		"雅辛":               "雅辛章",
		"3:190":            "仪姆兰的家属章 190",
		"surah 112":        "诚笃章",
		"112:1":            "诚笃章 1",
		"开端":               "开端章",
	} {
		var r database.ResolvedRef
		c.mustJSON("GET", "/api/v1/resolve?q="+url.QueryEscape(q), nil, &r)
		if r.Label != want {
			t.Fatalf("resolve(%q) = %q，期望 %q", q, r.Label, want)
		}
	}
	// 节号越界收缩：黄牛章最大 286
	var r database.ResolvedRef
	c.mustJSON("GET", "/api/v1/resolve?q="+url.QueryEscape("2:286"), nil, &r)
	if r.Ayah != 286 || r.EndAyah != 286 {
		t.Fatalf("末节越界收缩异常: %+v", r)
	}
	if status, _, _ := c.do("GET", "/api/v1/resolve?q="+url.QueryEscape("2:999"), nil, nil); status != 404 {
		t.Fatalf("节号越界应返回 404，实际 %d", status)
	}
	if status, _, _ := c.do("GET", "/api/v1/resolve?q=no+such+surah+1:1", nil, nil); status != 404 {
		t.Fatalf("无法识别的引用应返回 404，实际 %d", status)
	}
	if status, _, _ := c.do("GET", "/api/v1/resolve?q=999", nil, nil); status != 404 {
		t.Fatalf("超出章号的数字应返回 404，实际 %d", status)
	}
	var shz database.ResolvedRef
	c.mustJSON("GET", "/api/v1/resolve?q=99", nil, &shz)
	if shz.SurahID != 99 || shz.Label != "地震章" {
		t.Fatalf("纯数字章号解析异常: %+v", shz)
	}
}

func TestEncyclopediaTopicsAndRandom(t *testing.T) {
	c, _ := setupTestServer(t)
	var list database.EncyclopediaList
	c.mustJSON("GET", "/api/v1/encyclopedia", nil, &list)
	if len(list.Entries) != 36 || len(list.Categories) < 4 {
		t.Fatalf("百科列表异常: entries=%d cats=%d", len(list.Entries), len(list.Categories))
	}
	var detail database.EncyclopediaDetail
	c.mustJSON("GET", "/api/v1/encyclopedia/tawhid", nil, &detail)
	if detail.Name != "讨黑德（认主独一）" || len(detail.Related) < 1 {
		t.Fatalf("百科详情异常: %+v", detail)
	}
	if status, _, _ := c.do("GET", "/api/v1/encyclopedia/not-exist", nil, nil); status != 404 {
		t.Fatalf("未知词条应返回 404，实际 %d", status)
	}

	var topics struct {
		Topics []database.TopicSummary `json:"topics"`
	}
	c.mustJSON("GET", "/api/v1/topics", nil, &topics)
	if len(topics.Topics) != 15 {
		t.Fatalf("主题数=%d，期望 15", len(topics.Topics))
	}
	total := 0
	for _, tp := range topics.Topics {
		total += tp.Count
		if tp.Preview.Text == "" || tp.Count != 10 {
			t.Fatalf("主题预览异常: %+v", tp)
		}
	}
	if total != 150 {
		t.Fatalf("主题经文总数=%d，期望 150", total)
	}
	var sabr database.TopicDetail
	c.mustJSON("GET", "/api/v1/topics/sabr", nil, &sabr)
	if sabr.Name != "坚忍" || len(sabr.Ayahs) != 10 || sabr.Ayahs[0].Label != "黄牛章 153" {
		t.Fatalf("主题详情异常: %+v", sabr)
	}

	for _, version := range []string{"zh-majian", "zh-mazhonggang", "ar-uthmani"} {
		var rv database.RandomAyah
		c.mustJSON("GET", "/api/v1/random?version="+version, nil, &rv)
		if rv.Text == "" || rv.Label == "" || rv.SurahID == 0 {
			t.Fatalf("随机经文(%s)异常: %+v", version, rv)
		}
	}
	// 每日经文按编号轮换
	var da database.DailyAyah
	c.mustJSON("GET", "/api/v1/daily", nil, &da)
	if da.Text == "" || da.Note == "" {
		t.Fatalf("每日经文异常: %+v", da)
	}
	c.mustJSON("GET", "/api/v1/daily/2", nil, &da)
	if da.Text == "" {
		t.Fatalf("按编号取每日经文异常")
	}
}

func TestReadingPlansLifecycle(t *testing.T) {
	c, _ := setupTestServer(t)
	var list struct {
		Plans []database.PlanSummary `json:"plans"`
	}
	c.mustJSON("GET", "/api/v1/plans", nil, &list)
	if len(list.Plans) != 7 {
		t.Fatalf("计划数=%d，期望 7", len(list.Plans))
	}
	days := 0
	for _, p := range list.Plans {
		days += p.Days
		if p.Started {
			t.Fatalf("初始计划不应为已开始: %+v", p)
		}
	}
	if days != 730 {
		t.Fatalf("计划总天数=%d，期望 730", days)
	}
	var detail database.PlanDetail
	c.mustJSON("GET", "/api/v1/plans/famous", nil, &detail)
	if detail.Days != 21 || len(detail.Schedule) != 21 || detail.Schedule[0].Title != "开端章" || len(detail.Schedule[0].Readings) != 1 ||
		detail.Schedule[0].Readings[0].SurahID != 1 || detail.Schedule[0].Readings[0].StartAyah != 1 || detail.Schedule[0].Readings[0].EndAyah != 7 {
		t.Fatalf("名篇选读计划内容异常: %+v", detail.Schedule[0])
	}
	var jz database.PlanDetail
	c.mustJSON("GET", "/api/v1/plans/juz30", nil, &jz)
	if jz.Days != 30 || len(jz.Schedule) != 30 {
		t.Fatalf("月读计划异常")
	}
	// 未开始不能打卡
	if status, _, _ := c.do("POST", "/api/v1/plans/famous/progress", map[string]any{"day": 1, "done": true}, nil); status != 400 {
		t.Fatalf("未开始打卡应返回 400，实际 %d", status)
	}
	// 开始
	c.mustJSON("POST", "/api/v1/plans/famous/start", map[string]any{}, &detail)
	if !detail.Started || detail.TodayDay != 1 || detail.CompletedDays != 0 || detail.TodayDone || detail.Schedule[0].IsToday != true {
		t.Fatalf("开始计划后的状态异常: %+v", detail.PlanSummary)
	}
	// 打卡第 1 天
	c.mustJSON("POST", "/api/v1/plans/famous/progress", map[string]any{"day": 1, "done": true}, &detail)
	if detail.CompletedDays != 1 || !detail.TodayDone || !detail.Schedule[0].Done || detail.Finished {
		t.Fatalf("打卡第 1 天异常: %+v", detail.PlanSummary)
	}
	// 取消第 1 天
	c.mustJSON("POST", "/api/v1/plans/famous/progress", map[string]any{"day": 1, "done": false}, &detail)
	if detail.CompletedDays != 0 || detail.TodayDone {
		t.Fatalf("取消打卡异常: %+v", detail.PlanSummary)
	}
	// 打满全部 21 天
	for d := 1; d <= 21; d++ {
		c.mustJSON("POST", "/api/v1/plans/famous/progress", map[string]any{"day": d, "done": true}, &detail)
	}
	if detail.CompletedDays != 21 || !detail.Finished || detail.Percent != 100 {
		t.Fatalf("完成计划后的状态异常: %+v", detail.PlanSummary)
	}
	// 重新开始
	c.mustJSON("POST", "/api/v1/plans/famous/start", map[string]any{"restart": true}, &detail)
	if !detail.Started || detail.CompletedDays != 0 || detail.Finished || detail.Percent != 0 {
		t.Fatalf("重新开始计划异常: %+v", detail.PlanSummary)
	}
	// 退出计划
	c.mustJSON("DELETE", "/api/v1/plans/famous", nil, nil)
	c.mustJSON("GET", "/api/v1/plans/famous", nil, &detail)
	if detail.Started || detail.CompletedDays != 0 {
		t.Fatalf("退出计划后仍有残留: %+v", detail.PlanSummary)
	}
	// 非法计划
	if status, _, _ := c.do("POST", "/api/v1/plans/nope/start", map[string]any{}, nil); status != 404 {
		t.Fatalf("不存在的计划应返回 404，实际 %d", status)
	}
}

func TestAnnotationsReadingAndExport(t *testing.T) {
	c, _ := setupTestServer(t)
	// 阅读进度
	var sum database.UserSummary
	c.mustJSON("POST", "/api/v1/reading/progress", map[string]any{"surah_id": 2, "translation": "zh-majian"}, &sum)
	if sum.SurahsRead != 1 || sum.LastRead == nil || sum.LastRead.Label != "黄牛章" || sum.Streak < 1 || !sum.TodayRead || sum.Percent <= 0 {
		t.Fatalf("阅读进度记录异常: %+v", sum)
	}
	// 书签 / 高亮 / 笔记
	c.mustJSON("POST", "/api/v1/bookmarks", map[string]any{"surah_id": 2, "ayah": 255, "translation": "zh-majian", "active": true}, nil)
	c.mustJSON("POST", "/api/v1/highlights", map[string]any{"surah_id": 2, "ayah": 255, "translation": "zh-majian", "color": "rose"}, nil)

	var noteResp struct {
		Note *database.NoteItem `json:"note"`
	}
	c.mustJSON("POST", "/api/v1/notes", map[string]any{"surah_id": 2, "ayah": 255, "translation": "zh-majian", "content": "宝座经文，认主独一的总结。"}, &noteResp)
	if noteResp.Note == nil || noteResp.Note.ID == 0 {
		t.Fatalf("笔记保存失败")
	}
	var ann database.SurahAnnotations
	c.mustJSON("GET", "/api/v1/annotations?surah=2", nil, &ann)
	if len(ann.Bookmarks) != 1 || ann.Highlights["255"] != "rose" || ann.Notes["255"].Content == "" {
		t.Fatalf("章标注读取异常: %+v", ann)
	}
	// 非法高亮色
	if status, _, _ := c.do("POST", "/api/v1/highlights", map[string]any{"surah_id": 2, "ayah": 255, "color": "rainbow"}, nil); status != 400 {
		t.Fatalf("非法颜色应返回 400，实际 %d", status)
	}
	// 非法经节
	if status, _, _ := c.do("POST", "/api/v1/bookmarks", map[string]any{"surah_id": 1, "ayah": 99, "active": true}, nil); status != 400 {
		t.Fatalf("越界经节应返回 400，实际 %d", status)
	}
	// 书房
	var lib database.Library
	c.mustJSON("GET", "/api/v1/library", nil, &lib)
	if len(lib.Bookmarks) != 1 || len(lib.Highlights) != 1 || len(lib.Notes) != 1 {
		t.Fatalf("书房数量异常: b=%d h=%d n=%d", len(lib.Bookmarks), len(lib.Highlights), len(lib.Notes))
	}
	if lib.Notes[0].Label != "黄牛章 255" || !strings.Contains(lib.Notes[0].Text, "真主") || lib.Notes[0].Content == "" {
		t.Fatalf("书房笔记内容异常: %+v", lib.Notes[0])
	}
	// 导出 Markdown
	status, hdr, md := c.do("GET", "/api/v1/export/markdown", nil, nil)
	if status != 200 || !strings.HasPrefix(hdr.Get("Content-Type"), "text/markdown") || !strings.Contains(hdr.Get("Content-Disposition"), "attachment") {
		t.Fatalf("导出响应头异常: status=%d ct=%q cd=%q", status, hdr.Get("Content-Type"), hdr.Get("Content-Disposition"))
	}
	mdStr := string(md)
	for _, want := range []string{"# 明灯 · 我的读经笔记", "## 一、笔记", "黄牛章 255", "宝座经文，认主独一的总结。", "## 二、高亮经文", "## 三、书签"} {
		if !strings.Contains(mdStr, want) {
			t.Fatalf("导出的 Markdown 缺少 %q:\n%s", want, mdStr)
		}
	}
	// 摘要
	var u database.UserSummary
	c.mustJSON("GET", "/api/v1/user/summary", nil, &u)
	if u.Bookmarks != 1 || u.Highlights != 1 || u.Notes != 1 || u.SurahsRead != 1 {
		t.Fatalf("用户摘要异常: %+v", u)
	}
	// 取消书签/高亮、删除笔记（空内容）
	c.mustJSON("POST", "/api/v1/bookmarks", map[string]any{"surah_id": 2, "ayah": 255, "active": false}, nil)
	c.mustJSON("POST", "/api/v1/highlights", map[string]any{"surah_id": 2, "ayah": 255, "color": ""}, nil)
	c.mustJSON("POST", "/api/v1/notes", map[string]any{"surah_id": 2, "ayah": 255, "content": "   "}, &noteResp)
	c.mustJSON("GET", "/api/v1/library", nil, &lib)
	if len(lib.Bookmarks) != 0 || len(lib.Highlights) != 0 || len(lib.Notes) != 0 || noteResp.Note != nil {
		t.Fatalf("清除标注失败: b=%d h=%d n=%d", len(lib.Bookmarks), len(lib.Highlights), len(lib.Notes))
	}
}

func TestSystemInfoAndBackup(t *testing.T) {
	c, _ := setupTestServer(t)
	var info database.SystemInfo
	c.mustJSON("GET", "/api/v1/system/info", nil, &info)
	if info.Integrity != "ok" || info.DBSize < 10<<20 || info.Stats.Surahs != 114 || info.DBPath == "" || info.GoVersion == "" {
		t.Fatalf("系统信息异常: %+v", info)
	}
	if info.DBJournalMode != "delete" {
		t.Fatalf("日志模式=%q，期望 delete（不产生长期 WAL 文件）", info.DBJournalMode)
	}
	var res database.BackupResult
	start := time.Now()
	c.mustJSON("POST", "/api/v1/system/backup", map[string]any{}, &res)
	t.Logf("备份耗时: %v，文件 %.1f MB", time.Since(start), float64(res.Size)/1024/1024)
	if res.Size < 10<<20 {
		t.Fatalf("备份文件过小: %d", res.Size)
	}
	if _, err := os.Stat(res.Path); err != nil {
		t.Fatalf("备份文件不存在: %v", err)
	}
	if !strings.Contains(filepath.Base(res.Path), "quran-backup-") {
		t.Fatalf("备份文件名异常: %s", res.Path)
	}
	// 备份应可作为独立 SQLite 打开且通过完整性检查
	backupDB, err := database.Open(res.Path)
	if err != nil {
		t.Fatalf("打开备份失败: %v", err)
	}
	_ = backupDB.Close()
	c.mustJSON("GET", "/api/v1/system/info", nil, &info)
	if len(info.Backups) == 0 || info.Backups[0].Name != filepath.Base(res.Path) {
		t.Fatalf("最近备份列表异常: %+v", info.Backups)
	}
	var ok map[string]any
	c.mustJSON("POST", "/api/v1/system/optimize", map[string]any{}, &ok)
	if ok["ok"] != true {
		t.Fatalf("optimize 返回异常: %+v", ok)
	}
}
