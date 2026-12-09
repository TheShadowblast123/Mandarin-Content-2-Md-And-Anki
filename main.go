package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"github.com/go-ego/gpy"
	"github.com/go-ego/gse"
	"log"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

var seg gse.Segmenter

type Entry struct {
	Simplified  string            `json:"simplified"`
	Traditional string            `json:"traditional"`
	Pinyin      []string          `json:"pinyin"`
	Definitions map[string]string `json:"definitions"`
}
type Dictionary map[string]Entry

var dict Dictionary

//go:embed all_cedict.json
var cedict []byte

func main() {
	seg.LoadDictEmbed("zh")
	if err := json.Unmarshal(cedict, &dict); err != nil {
		log.Fatal(err)
	}
	input := `【文/地球人研究报告】

几天前跟着越野车队去草原玩耍，小姨坐在第二辆车上，听着优雅的音乐、望着前方踩着石子雀跃地带着路的领头车，脑中却总是时不时闪出这样一个场景——

前方领头车突然被一发RPG击中，天顿时暗了下来，火光四溅、耳鸣目眩，枪林弹雨声砸在车窗玻璃和门框上，几秒后一个战友把我从废墟中拉出，我抄起身边还剩9发子弹的手枪开始反击……

回过神来，看到前面依然吊儿郎当无事发生的头车，突觉一阵沮丧。

这说明“游戏脑”的症状又犯了。

1.什么是真正的游戏脑

“游戏脑”这个概念，本是来自NHK出版，日本一位大学讲师森昭雄所著的《游戏脑的恐怖》。其中提到，游戏中的暴力可能会让青少年形成易怒性格，暴露镜头又会导致羞耻心降低等问题，总体表现为理性感知的降低。

森教授这个理论刚问世的时候，以日本为圆心在世界范围内造成了很大的影响，中国媒体也是从那个时候开始频繁妖魔化电子游戏的。“游戏脑”的理论出现后一度遭到了日本社会各界的强烈反击，认为森教授是夸大其词，没有严谨的科学依据。但是争论的结果，还是让“游戏脑”这个词深入人心。

但这都不是今天要说的重点。

这个争论到现在已经快20年了，随着那一批玩家都已长大成人，“游戏脑”危言耸听的传言早已不攻自破。然而，越来越多的游戏玩家发现，虽然不愿承认，但常玩游戏对自己的大脑并非没有影响，也并非不会对自己看事物的方式发生改变。

只是人们一直没有搞清楚，发生改变究竟是什么。

比如，某6玩家会出现看到摄像头就有一枪打掉的冲动：

点击查看大图

这种感觉叫什么，现实世界虚拟世界分不清，“游戏脑”实锤。用长辈的话说就是，“这孩子玩游戏玩傻了”。

所以真正的游戏脑，不是像森教授书里写的那样，是让人“认识不到人死不能复生”“对世界充满暴力倾向”，而是看到下面这样的画面率先联想到：“从这里爬上去好像能发现隐藏路线耶！”

点击查看大图

如果有这类症状，别解释，我单方面宣布你就是游戏脑了。

2.游戏脑初级阶段

别担心，游戏脑不可怕。

它只是意味着你看世界的方式，会有一部分与普通人不一样，但这可不一定就是什么坏事。就像皇帝的新装中描述的那样，愚蠢的普通人“看不到美丽的衣服”，而进化出“游戏脑”的人意味着看世界多了一个新的视角，看到了同一个世界的另一种可能。

比如，没有经过游戏训练的普通人，最多只能对着这张图说出“海上有个堡垒好好看”这种庸俗的辞藻：

点击查看大图

而作为游戏玩家，他可以轻易地为这个曾经的热那亚共和国的海上堡垒找到诸多合理的存在可能，还能引经据典地搬出《勇者斗恶龙》的地图进行比照：

点击查看大图

游戏的制作本来是基于现实，并高于现实，但玩家们见过的高于现实的场景太多，自然会对现实中的场景进行不同程度的“拔高”。

当大脑不自觉地开始进行“拔高”的时候，就是“游戏脑”开始运作的时候。因此萌新游戏脑最常见的反应就是——“这个场景好像在游戏里见过”。

看这位朋友，他在海边散步的时候看到海里飘过来一面制作精良的盾牌，第一反应竟然不是赶紧把盾牌揣兜里回家卖废铁，而是拍照发推说：

“不知这位勇者的冒险顺利完成了吗？”

点击查看大图

再有当朋友邀你去他家玩耍的时候，你看到这样的地毯会忍不住用游戏脑开启“天眼”，烂熟于心地知道他家一定有个隐藏的地下室。

而当你意识到，一些场景的出现一定是有意义的时候——

“我从游戏里学到，这个猫想给我一个支线任务。”

你已经是“资深游戏脑”了。`

	fmt.Println(input)
	sentenceInput := "你已经是“资深游戏脑”了"
	contentPath := "contentPath"
	sentencesPath := "sentencesPath"
	wordsPath := "wordsPath"
	contentFile := "contentFile"
	sentenceFile := "sentenceFile"
	wordFile := "wordFile"
	contentName := "contentName"
	divider("Content")
	contentRes := ContentParse(input, contentPath, sentencesPath, contentFile, contentName)
	for _, c := range contentRes {
		fmt.Printf("%s\n", c)
	}
	divider("")
	divider("Sentences")
	SentenceParse(sentenceInput, sentencesPath, sentenceFile, contentName)
	divider("")
	divider("Word")
	hanzi := "资深"
	WordParse(hanzi, wordsPath, wordFile, sentenceFile)
	divider("")
	//	HanziParse(input, hanziPath, hanziFile, contentName)
	//we are not doing Hanzi

}

func divider(s string) {
	if s == "" {
		fmt.Printf("\n=================\nEND")
		return
	}
	fmt.Printf("\n=================\n%s\n=================\n", s)

}
func ContentParse(input, path, sentencesPath, file, contentName string) []string {
	// TODO: append current content to file, via contentName

	outfile := filepath.Join(path, contentName, ".md")
	endPunct := []rune{'。', '.', '!', '?', '？', '！'}
	pairPunct := []rune{'\'', '"', '《', '‘', '“', '﹏', '“', '‘'}
	matchPunct := []rune{'\'', '"', '》', '’', '”', '﹏', '”', '’'}
	lines := strings.Split(input, "\n")
	output := make([]string, 0, len(lines)*2+5)
	output = append(output, "# Content")
	output = append(output, strings.Split(input, "\n")...)
	output = append(output, []string{"", "", ""}...)
	output = append(output, "# Notes")
	sentence := []rune{}
	matcher := -1
	for _, i := range input {
		if unicode.Is(unicode.Punct, i) {
			if matcher != -1 {
				if i == matchPunct[matcher] {
					sentence = append(sentence, i)
					matcher = -1
					continue
				}
			}
			if slices.Contains(endPunct, i) && matcher == -1 {
				if len(sentence) == 0 || !hasHan(sentence) {
					sentence = append(sentence, i)
					continue
				}
				sentence = append(sentence, i)
				output = append(output, fileMD(string(sentence)))
				sentence = []rune{}
				continue
			}
			for idx, p := range pairPunct {
				if i == p {
					matcher = idx
					break
				}
			}
		}
		if i == '\n' {
			matcher = -1
			if len(sentence) == 0 || !hasHan(sentence) {

				sentence = []rune{}
				continue
			}

			output = append(output, fileMD(string(sentence)))

			sentence = []rune{}
			continue
		}
		sentence = append(sentence, i)
	}

	// TODO: write to outfile

	fmt.Println(outfile) // remove when we write to outfile

	return output
}
func fileMD(unclean string) string {
	cleaned := removeReserved(unclean)
	return fmt.Sprintf("[[%s]]", cleaned)

}
func hasHan(sentence []rune) bool {
	for _, s := range sentence {
		if unicode.Is(unicode.Han, s) {
			return true
		}
	}
	return false
}

func SentenceParse(input, path, file, contentName string) {
	//TODO: proof of concept on only one sentence, ContentParse has to concurrently call this function
	outfile := filepath.Join(path, removeReserved(input), ".md")
	fmt.Println(outfile)
	fmt.Printf("Sentence: %s\n\n", input)

	res := seg.Cut(input, true)
	fmt.Print("Spaced Sentence: ")
	words := ""
	for i, r := range res {
		fmt.Printf("%s ", r)
		var firstRune rune
		for _, c := range r {
			firstRune = c
			break
		}
		if unicode.Is(unicode.Han, firstRune) {
			words += fmt.Sprintf("[[%s]] ", r)
		}
		if i == len(res)-1 {
			fmt.Print("\n\n")
		}
	}
	fmt.Print("pinyin: ")
	a := gpy.NewArgs()
	a.Style = gpy.Tone
	b := gpy.Pinyin(input, a)
	out := ""
	length := len(b) - 1
	for j, c := range b {
		for i, d := range c {
			if i > 0 {
				out += "/"
			}
			out += d
		}
		if j == length {
			break
		}
		out += " "
	}
	out += "\n"
	fmt.Println(out)
	fmt.Print("Translation: \n\n\n\n")
	fmt.Printf("Words: %s\n\n", words)
	fmt.Printf("Content: [[%s]]\n", contentName)

}
func removeReserved(input string) string {
	reserved := []rune{'<', '>', ':', '"', '/', '\\', '|', '?', '*', '!', '@', '#', '$', '\n', '%', '&', '+', '~', '{', '}', 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30}
	const magicNumber = 120 // this is currently a magic number in all sincerity
	clean := make([]rune, 0, magicNumber)
	for _, i := range input {
		if slices.Contains(reserved, i) {
			continue
		}
		if len(clean) < magicNumber {
			clean = append(clean, i)
		}
	}

	return string(clean)
}
func WordParse(input, path, file, sentence string) {
	outfile := filepath.Join(path, removeReserved(input), ".md")
	fmt.Println(outfile)

	fmt.Printf("Word: %s\n\n", input)
	pinyins := ""
	definitions := ""
	data, ok := dict[input]
	if !ok {

		fmt.Printf("Pinyin: \n\nDefintion: \n\nSentence: %s\n", sentence)
	}
	pinyinLast := len(data.Pinyin) - 1
	for i, pinyin := range data.Pinyin {
		pinyins += ConvertNumberedPinyin(pinyin)
		if i < pinyinLast {
			pinyins += ", "
		}
	}
	fmt.Printf("Pinyin: %s\n\n", pinyins)
	defsLast := len(data.Definitions) - 1
	i := 0
	for p, def := range data.Definitions {
		definitions += fmt.Sprintf("\t- %s : %s", ConvertNumberedPinyin(p), def)
		if i < defsLast {
			definitions += "\n"
		}
		i++
	}
	fmt.Printf("Defintion:\n%s\n\n", definitions)
	fmt.Printf("Sentences: %s\n", sentence)
}

var toneMap = map[rune][]rune{
	'a': {'ā', 'á', 'ǎ', 'à', 'a'},
	'e': {'ē', 'é', 'ě', 'è', 'e'},
	'i': {'ī', 'í', 'ǐ', 'ì', 'i'},
	'o': {'ō', 'ó', 'ǒ', 'ò', 'o'},
	'u': {'ū', 'ú', 'ǔ', 'ù', 'u'},
	'ü': {'ǖ', 'ǘ', 'ǚ', 'ǜ', 'ü'},
	'A': {'Ā', 'Á', 'Ǎ', 'À', 'A'},
	'E': {'Ē', 'É', 'Ě', 'È', 'E'},
	'I': {'Ī', 'Í', 'Ǐ', 'Ì', 'I'},
	'O': {'Ō', 'Ó', 'Ǒ', 'Ò', 'O'},
	'U': {'Ū', 'Ú', 'Ǔ', 'Ù', 'U'},
	'Ü': {'Ǖ', 'Ǘ', 'Ǚ', 'Ǜ', 'Ü'},
}

// ConvertNumberedPinyin converts words ending in tone numbers 1-5 to diacritics.
func ConvertNumberedPinyin(input string) string {
	// Matches letters (including v, ü, and u:) followed by a tone digit 1-5
	re := regexp.MustCompile(`(?i)([a-zü:]+)([1-5])`)

	return re.ReplaceAllStringFunc(input, func(match string) string {
		tone := int(match[len(match)-1] - '1') // Convert '1'-'5' to 0-4 index
		syllable := match[:len(match)-1]

		// Normalize 'v' and 'u:' to 'ü'
		syllable = strings.ReplaceAll(syllable, "u:", "ü")
		syllable = strings.ReplaceAll(syllable, "U:", "Ü")
		syllable = strings.ReplaceAll(syllable, "v", "ü")
		syllable = strings.ReplaceAll(syllable, "V", "Ü")

		// Neutral tone (5) requires no diacritic
		if tone == 4 {
			return syllable
		}

		runes := []rune(syllable)
		targetIdx := findVowelIndex(runes)

		if targetIdx != -1 {
			if replacements, exists := toneMap[runes[targetIdx]]; exists {
				runes[targetIdx] = replacements[tone]
			}
		}

		return string(runes)
	})
}

// findVowelIndex determines which vowel gets the tone mark based on standard Pinyin rules.
func findVowelIndex(runes []rune) int {
	lower := []rune(strings.ToLower(string(runes)))

	// Rule 1: 'a' or 'e' always takes the tone mark
	for i, r := range lower {
		if r == 'a' || r == 'e' {
			return i
		}
	}

	// Rule 2: In 'ou', 'o' takes the tone mark
	for i := 0; i < len(lower)-1; i++ {
		if lower[i] == 'o' && lower[i+1] == 'u' {
			return i
		}
	}

	// Rule 3: Otherwise, the last vowel takes the tone mark
	for i := len(lower) - 1; i >= 0; i-- {
		if strings.ContainsRune("iouü", lower[i]) {
			return i
		}
	}

	return -1
}
