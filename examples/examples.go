package main

import (
	"fmt"
	"github.com/go-ego/gpy"
	"github.com/go-ego/gpy/phrase"
	"github.com/go-ego/gse"
	"github.com/go-ego/gse/hmm/pos"
	"github.com/liuzl/gocc"
	"log"
	"regexp"
	"unicode"
)

var (
	text = "Hello world, Helloworld. Winter is coming! こんにちは世界, 你好世界."

	new, _ = gse.New("zh,testdata/test_en_dict3.txt", "alpha")

	seg    gse.Segmenter
	posSeg pos.Segmenter
)

func main() {
	Divider(" RUNNING UNICODE TEST")
	unicodetest := "Hello 世界 123"
	for _, r := range unicodetest {
		if unicode.Is(unicode.Han, r) {
			fmt.Printf("%c is a Chinese character\n", r)
		}
	}

	Divider(" END UNICODE TEST")
	Divider(" GSE TEST")
	gseMain()
	Divider(" END GSE TEST")
	Divider(" GPY1 TEST")
	gpyMain1()
	Divider(" END GPY1  TEST")
	Divider(" GPY2  TEST")
	gpyMain2()
	Divider(" END GPY2 TEST")
	Divider(" GPY3 TEST")
	gpyMain3()
	Divider(" END GPY3 TEST")
	Divider(" GOCC TEST")
	goccMain()
	Divider(" END GOCC TEST")
	Divider(" END ALL TESTS")
}
func Divider(out string) {
	fmt.Println(out)
	fmt.Println("====================")

}
func gseMain() {
	// Loading the default dictionary
	seg.LoadDict()
	// Loading the default dictionary with embed
	// seg.LoadDictEmbed()
	//
	// Loading the Simplified Chinese dictionary
	// seg.LoadDict("zh_s")
	// seg.LoadDictEmbed("zh_s")
	//
	// Loading the Traditional Chinese dictionary
	// seg.LoadDict("zh_t")
	//
	// Loading the Japanese dictionary
	// seg.LoadDict("jp")
	//
	// Load the dictionary
	// seg.LoadDict("your gopath"+"/src/github.com/go-ego/gse/data/dict/dictionary.txt")

	cut()

	segCut()
}
func gpyMain1() {
	test := `西雅图都会区; 长夜漫漫, winter is coming!`
	args := gpy.Args{
		Style:     gpy.Tone,
		Heteronym: true}

	py := gpy.Pinyin(test, args)
	fmt.Println("gpy:", py)
	// gpy: [[xī] [yǎ yā yá] [tú] [dōu dū] [huì kuài] [qū ōu] [;] [ ] [zhǎng cháng] ...]

	s := gpy.ToString(py)
	fmt.Println("gpy string:", s)
	// gpy string: xī yǎ tú dōu huì qū; zhǎng yè màn màn, winter is coming!
}
func gpyMain2() {
	hans := "中国话"

	// default style
	a := gpy.NewArgs()
	fmt.Println(gpy.Pinyin(hans, a))
	// [[zhong] [guo] [hua]]

	// with tone marks
	a.Style = gpy.Tone
	fmt.Println(gpy.Pinyin(hans, a))
	// [[zhōng] [guó] [huà]]

	// tones as numbers after the vowel
	a.Style = gpy.Tone2
	fmt.Println(gpy.Pinyin(hans, a))
	// [[zho1ng] [guo2] [hua4]]

	// tones as numbers at the end
	a.Style = gpy.Tone3
	fmt.Println(gpy.Pinyin(hans, a))
	// [[zhong1] [guo2] [hua4]]

	// heteronym mode
	a = gpy.NewArgs()
	a.Heteronym = true
	fmt.Println(gpy.Pinyin(hans, a))
	// [[zhong zhong] [guo] [hua]]
	a.Style = gpy.Tone2
	fmt.Println(gpy.Pinyin(hans, a))
	// [[zho1ng zho4ng] [guo2] [hua4]]

	fmt.Println(gpy.LazyPinyin(hans, gpy.NewArgs()))
	// [zhong guo hua]

	fmt.Println(gpy.Convert(hans, nil))
	// [[zhong] [guo] [hua]]

	fmt.Println(gpy.LazyConvert(hans, nil))
	// [zhong guo hua]

	fmt.Println(gpy.Py(hans))
	// zhong guo hua
}
func gpyMain3() {
	test := `西雅图都会区; 长夜漫漫, winter is coming!`
	// use the embedded gse segmentation dict
	if err := phrase.LoadGseDict("zh"); err != nil {
		log.Fatal(1)
	}
	// convert a Chinese paragraph to pinyin
	fmt.Println("gpy phrase:", phrase.Paragraph(test))
	// xi ya tu dou hui qu; chang ye man man, winter is coming!

	// customize the pinyin of a word
	// (same as: phrase.DictAdd["都会区"] = "dū huì qū")
	phrase.AddDict("都会区", "dū huì qū")
	fmt.Println("gpy phrase:", phrase.Paragraph(test))
}
func goccMain() {
	s2t, err := gocc.New("s2t")
	if err != nil {
		log.Fatal(err)
	}
	in := `自然语言处理是人工智能领域中的一个重要方向。`
	out, err := s2t.Convert(in)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s\n%s\n", in, out)
	//自然语言处理是人工智能领域中的一个重要方向。
	//自然語言處理是人工智能領域中的一個重要方向。
}
func cut() {
	hmm := new.Cut(text, true)
	fmt.Println("cut use hmm: ", hmm)

	hmm = new.CutSearch(text, true)
	fmt.Println("cut search use hmm: ", hmm)
	fmt.Println("analyze: ", new.Analyze(hmm, text))

	hmm = new.CutAll(text)
	fmt.Println("cut all: ", hmm)

	reg := regexp.MustCompile(`(\d+年|\d+月|\d+日|[\p{Latin}]+|[\p{Hangul}]+|\d+\.\d+|[a-zA-Z0-9]+)`)
	text1 := `헬로월드 헬로 서울, 2021年09月10日, 3.14`
	hmm = seg.CutDAG(text1, reg)
	fmt.Println("Cut with hmm and regexp: ", hmm, hmm[0], hmm[6])
}

func analyzeAndTrim(cut []string) {
	a := seg.Analyze(cut, "")
	fmt.Println("analyze the segment: ", a)

	cut = seg.Trim(cut)
	fmt.Println("cut all: ", cut)

	fmt.Println(seg.String(text, true))
	fmt.Println(seg.Slice(text, true))
}

func cutPos() {
	po := seg.Pos(text, true)
	fmt.Println("pos: ", po)
	po = seg.TrimPos(po)
	fmt.Println("trim pos: ", po)
	//pos.WithGse(seg)
	po = posSeg.Cut(text, true)
	fmt.Println("pos: ", po)

	po = posSeg.TrimWithPos(po, "zg")
	fmt.Println("trim pos: ", po)
}

func segCut() {
	// Text Segmentation
	tb := []byte(text)
	fmt.Println(seg.String(text, true))

	segments := seg.Segment(tb)
	// Handle word segmentation results, search mode
	fmt.Println(gse.ToString(segments, true))
}
