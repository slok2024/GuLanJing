package database

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// surahAliases 补充常见拉丁转写与中文别称（不含“章”字的形式自动生成）。
var surahAliases = map[int][]string{
	1: {"al-fatiha", "fatiha", "开端", "法提哈"}, 2: {"al-baqarah", "baqarah", "黄牛"},
	3: {"aal-imran", "al-imran", "imran", "仪姆兰的家属", "仪姆兰"}, 4: {"an-nisa", "nisa", "妇女"},
	5: {"al-maaida", "al-maidah", "maidah", "筵席"}, 6: {"al-anaam", "anam", "牲畜"},
	7: {"al-araaf", "aaraf", "高处"}, 8: {"al-anfaal", "anfal", "战利品"},
	9: {"at-tawba", "tawba", "taubah", "忏悔"}, 10: {"yunus", "优努斯"},
	11: {"hud", "胡德"}, 12: {"yusuf", "优素福"}, 13: {"ar-rad", "rad", "雷霆"},
	14: {"ibrahim", "易卜拉欣"}, 15: {"al-hijr", "hijr", "石谷"}, 16: {"an-nahl", "nahl", "蜜蜂"},
	17: {"al-israa", "isra", "夜行"}, 18: {"al-kahf", "kahf", "山洞"}, 19: {"maryam", "麦尔彦"},
	20: {"taa-haa", "taha", "塔哈"}, 21: {"al-anbiyaa", "anbiya", "众先知"}, 22: {"al-hajj", "hajj", "朝觐"},
	23: {"al-muminoon", "muminoon", "信士"}, 24: {"an-noor", "noor", "光明"}, 25: {"al-furqaan", "furqan", "准则"},
	26: {"ash-shuaraa", "shuara", "众诗人"}, 27: {"an-naml", "naml", "蚂蚁"}, 28: {"al-qasas", "qasas", "故事"},
	29: {"al-ankaboot", "ankabut", "蜘蛛"}, 30: {"ar-room", "room", "罗马"}, 31: {"luqman", "鲁格曼"},
	32: {"as-sajda", "sajda", "叩头"}, 33: {"al-ahzaab", "ahzab", "同盟军"}, 34: {"saba", "赛百邑"},
	35: {"faatir", "fatir", "创造者"}, 36: {"yaseen", "ya-sin", "雅辛"}, 37: {"as-saaffaat", "saaffat", "列班者"},
	38: {"saad", "sad", "萨德"}, 39: {"az-zumar", "zumar", "队伍"}, 40: {"al-ghaafir", "ghafir", "赦宥者"},
	41: {"fussilat", "奉示"}, 42: {"ash-shura", "shura", "商议"}, 43: {"az-zukhruf", "zukhruf", "金饰"},
	44: {"ad-dukhaan", "dukhan", "烟雾"}, 45: {"al-jaathiya", "jathiyah", "屈膝"}, 46: {"al-ahqaf", "ahqaf", "沙丘"},
	47: {"muhammad", "穆罕默德"}, 48: {"al-fath", "fath", "胜利"}, 49: {"al-hujuraat", "hujurat", "寝室"},
	50: {"qaaf", "qaf", "戛弗"}, 51: {"adh-dhaariyat", "dhariyat", "播种者"}, 52: {"at-tur", "tur", "山岳"},
	53: {"an-najm", "najm", "星宿"}, 54: {"al-qamar", "qamar", "月亮"}, 55: {"ar-rahman", "rahman", "至仁主"},
	56: {"al-waaqia", "waqiah", "事件"}, 57: {"al-hadid", "hadid", "铁"}, 58: {"al-mujaadila", "mujadila", "辩诉者"},
	59: {"al-hashr", "hashr", "放逐"}, 60: {"al-mumtahanah", "mumtahanah", "受考验的妇人"}, 61: {"as-saff", "saff", "列阵"},
	62: {"al-jumuah", "jumuah", "聚礼"}, 63: {"al-munaafiqoon", "munafiqun", "伪信者"}, 64: {"at-taghaabun", "taghabun", "相欺"},
	65: {"at-talaaq", "talaq", "离婚"}, 66: {"at-tahrim", "tahrim", "禁令"}, 67: {"al-mulk", "mulk", "国权"},
	68: {"al-qalam", "qalam", "笔"}, 69: {"al-haaqqa", "haqqah", "真灾"}, 70: {"al-maarij", "marij", "天梯"},
	71: {"nuh", "努哈"}, 72: {"al-jinn", "jinn", "精灵"}, 73: {"al-muzzammil", "muzzammil", "披衣的人"},
	74: {"al-muddaththir", "muddaththir", "盖被的人"}, 75: {"al-qiyaama", "qiyamah", "复活"},
	76: {"al-insaan", "insan", "dahr", "人"}, 77: {"al-mursalaat", "mursalat", "天使"},
	78: {"an-naba", "naba", "消息"}, 79: {"an-naaziaat", "naziat", "急掣的"}, 80: {"abasa", "皱眉"},
	81: {"at-takwir", "takwir", "黯黮"}, 82: {"al-infitaar", "infitar", "破裂"}, 83: {"al-mutaffifin", "称量不公"},
	84: {"al-inshiqaar", "inshiqaq", "绽裂"}, 85: {"al-burooj", "buruj", "十二宫"}, 86: {"at-taariq", "tariq", "启明星"},
	87: {"al-aaaala", "ala", "至高"}, 88: {"al-ghaashiya", "ghashiyah", "覆盖"}, 89: {"al-fajr", "fajr", "黎明"},
	90: {"al-balad", "balad", "地方"}, 91: {"ash-shams", "shams", "太阳"}, 92: {"al-layl", "layl", "黑夜"},
	93: {"ad-duhaa", "duha", "上午"}, 94: {"ash-sharh", "sharh", "inshirah", "开拓"},
	95: {"at-tin", "tin", "无花果"}, 96: {"al-alaq", "alaq", "血块"}, 97: {"al-qadr", "qadr", "高贵"},
	98: {"al-bayyinah", "bayyinah", "明证"}, 99: {"az-zalzalah", "zalzalah", "地震"}, 100: {"al-aadiyaat", "adiyat", "奔驰的马队"},
	101: {"al-qaariah", "qariah", "大难"}, 102: {"at-takaathur", "takathur", "竞赛富庶"}, 103: {"al-asr", "asr", "时光"},
	104: {"al-humazah", "humazah", "诽谤"}, 105: {"al-fil", "fil", "象"}, 106: {"quraish", "古莱氏"},
	107: {"al-maaun", "maun", "什物"}, 108: {"al-kawthar", "kawthar", "多福"}, 109: {"al-kaafiroon", "kafirun", "不信道的人们"},
	110: {"an-nasr", "nasr", "援助"}, 111: {"al-masad", "masad", "火焰", "莱海布"}, 112: {"al-ikhlaas", "ikhlas", "诚笃"},
	113: {"al-falaq", "falaq", "曙光"}, 114: {"an-naas", "nas", "人类"},
}

// 保证相同的别名不会误配到多章。
func (d *DB) aliasTable() []struct {
	alias   string
	surahID int
} {
	type pair struct {
		alias   string
		surahID int
	}
	seen := map[string]int{}
	all := d.Surahs()
	for _, s := range all {
		for _, a := range []string{s.Name, s.Roman, s.En, s.Code} {
			key := strings.ToLower(strings.TrimSpace(a))
			key = strings.ReplaceAll(key, " ", "")
			if key != "" {
				if _, ok := seen[key]; !ok {
					seen[key] = s.ID
				}
			}
			// “黄牛章”→“黄牛”
			if strings.HasSuffix(key, "章") {
				trimmed := strings.TrimSuffix(key, "章")
				if trimmed != "" {
					if _, ok := seen[trimmed]; !ok {
						seen[trimmed] = s.ID
					}
				}
			}
		}
	}
	for id, extras := range surahAliases {
		for _, a := range extras {
			key := strings.ToLower(strings.TrimSpace(a))
			key = strings.ReplaceAll(key, " ", "")
			if key == "" {
				continue
			}
			if _, ok := seen[key]; !ok {
				seen[key] = id
			}
		}
	}
	out := make([]struct {
		alias   string
		surahID int
	}, 0, len(seen))
	for a, id := range seen {
		out = append(out, struct {
			alias   string
			surahID int
		}{a, id})
	}
	sort.Slice(out, func(i, j int) bool {
		if len(out[i].alias) != len(out[j].alias) {
			return len(out[i].alias) > len(out[j].alias)
		}
		return out[i].alias < out[j].alias
	})
	return out
}

// refTailRe：别名后的尾部 —— “255”、“255-258”、“:255-258” 或 “2:255-258”。
var refTailRe = regexp.MustCompile(`^:?(?:(\d{1,3})\s*:\s*)?(\d{1,3})(?:\s*[-–—~至]\s*(\d{1,3}))?$`)

// directRefRe：整条查询形如 “2:255-258”。
var directRefRe = regexp.MustCompile(`^(\d{1,3})\s*:\s*(\d{1,3})(?:\s*[-–—~至]\s*(\d{1,3}))?$`)

// bareSurahRe：整条查询就是一个章号。
var bareSurahRe = regexp.MustCompile(`^(?:s|surah|sura|章)?\s*(\d{1,3})$`)

// normalizeRefInput 统一全角数字、冒号、破折号，并把“第 2 章 255 节”转为“2:255”。
func normalizeRefInput(q string) string {
	q = strings.TrimSpace(q)
	repl := strings.NewReplacer(
		"：", ":", "﹕", ":", "　", " ", "－", "-", "—", "-", "–", "-", "~", "-", "至", "-",
		"０", "0", "１", "1", "２", "2", "３", "3", "４", "4", "５", "5", "６", "6", "７", "7", "８", "8", "９", "9",
		"章", ":", "第", "", "节", "", "卷", ":",
	)
	q = repl.Replace(q)
	return strings.Join(strings.Fields(q), " ")
}

// ResolveReference 将“2:255”“黄牛 255”“山洞”等解析为结构化引用。
func (d *DB) ResolveReference(q string) (ResolvedRef, error) {
	raw := strings.TrimSpace(q)
	if raw == "" {
		return ResolvedRef{}, fmt.Errorf("%w: 引用为空", ErrBadRequest)
	}
	norm := normalizeRefInput(raw)
	lower := strings.ToLower(norm)

	// 前缀剥离：surah / 苏拉
	for _, pfx := range []string{"surah ", "sura ", "苏拉", "سورة"} {
		if strings.HasPrefix(lower, pfx) || strings.HasPrefix(norm, pfx) {
			norm = strings.TrimSpace(norm[len(pfx):])
			lower = strings.TrimSpace(lower[len(pfx):])
			break
		}
	}

	build := func(sid int, kind string, ayah, endAyah int) (ResolvedRef, error) {
		s, ok := d.surahByID(sid)
		if !ok {
			return ResolvedRef{}, ErrNotFound
		}
		if ayah > s.Ayahs {
			return ResolvedRef{}, fmt.Errorf("%w: %s 只有 %d 节", ErrNotFound, s.Name, s.Ayahs)
		}
		if endAyah > s.Ayahs {
			endAyah = s.Ayahs
		}
		if endAyah < ayah {
			endAyah = ayah
		}
		if ayah < 1 {
			ayah, endAyah = 0, 0
			kind = "surah"
		}
		ref := fmt.Sprintf("%d:%d", sid, ayah)
		if ayah == 0 {
			ref = fmt.Sprintf("%d", sid)
		}
		return ResolvedRef{
			Query: raw, Kind: kind, SurahID: sid, SurahCode: s.Code, SurahName: s.Name,
			Ayah: ayah, EndAyah: endAyah, Ref: ref,
			Label: formatAyahLabel(s, ayah, endAyah),
		}, nil
	}

	// 整条 “2:255-258”
	if m := directRefRe.FindStringSubmatch(norm); m != nil {
		sid, _ := strconv.Atoi(m[1])
		ayah, _ := strconv.Atoi(m[2])
		end := 0
		if m[3] != "" {
			end, _ = strconv.Atoi(m[3])
		}
		if end == 0 {
			end = ayah
		}
		return build(sid, "ayah", ayah, end)
	}
	// 整条 “2” / “s2”
	if m := bareSurahRe.FindStringSubmatch(lower); m != nil {
		sid, _ := strconv.Atoi(m[1])
		if sid >= 1 && sid <= SURAHMax {
			return build(sid, "surah", 0, 0)
		}
	}

	// 别名前缀匹配（长别名优先）
	type mrec struct {
		surahID int
		rest    string
	}
	var matches []mrec
	for _, a := range d.aliasTable() {
		if !strings.HasPrefix(lower, a.alias) {
			continue
		}
		rest := strings.TrimSpace(norm[len(a.alias):])
		if len(lower) > len(a.alias) {
			next := lower[len(a.alias)]
			if (next >= 'a' && next <= 'z') || next == '_' {
				continue
			}
		}
		matches = append(matches, mrec{surahID: a.surahID, rest: rest})
	}
	for _, m := range matches {
		if m.rest == "" {
			return build(m.surahID, "surah", 0, 0)
		}
		sub := refTailRe.FindStringSubmatch(m.rest)
		if sub == nil {
			continue
		}
		// 显式 “章:节”（sub[1]）优先于 “节号”（sub[2]）
		ayah, _ := strconv.Atoi(sub[2])
		end := 0
		if sub[3] != "" {
			end, _ = strconv.Atoi(sub[3])
		}
		if end == 0 {
			end = ayah
		}
		return build(m.surahID, "ayah", ayah, end)
	}
	return ResolvedRef{}, fmt.Errorf("%w: 无法识别章节引用", ErrNotFound)
}

// SURAHMax 是全经章数。
const SURAHMax = 114
