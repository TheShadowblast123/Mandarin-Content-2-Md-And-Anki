package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/go-ego/gpy"
	"github.com/go-ego/gse"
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
	fakeArgs := /*os.Args*/ []string{"mcm2ma", "./Notes/", "./New Content/"} // This should be a value from commandline arguments for now it is hard coded
	// this even simulates the offset
	if /*len(os.Args)*/ len(fakeArgs) < 3 {
		log.Fatalf("Got args: %s, need 3. [program] [notes directory] [new content directory]" /*os.Args*/, fakeArgs)
	}

	//notesBaseDir := fakeArgs[1]  //
	newContentDir := fakeArgs[2] //
	entries, err := os.ReadDir(newContentDir)
	if err != nil {
		log.Fatal(err)
	}
	var inputs []map[string]string
	for _, entry := range entries {
		if entry.IsDir() || !strings.EqualFold(filepath.Ext(entry.Name()), ".txt") {
			continue
		}
		path := filepath.Join(newContentDir, entry.Name())
		content, err := os.ReadFile(path)
		if err != nil {
			log.Printf("Failed to read %s: %v", path, err)
			continue
		}
		inputs = append(inputs, map[string]string{
			entry.Name(): string(content),
		})
	}
	input := inputs[0]["test_blog"] // REMOVE LATER THIS IS FOR TESTING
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
