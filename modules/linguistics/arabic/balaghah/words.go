package balaghah

import (
	"strings"

	"app/modules/linguistics/arabic"
)

// This file holds the words that show a style, as tables a teacher reads and adds to, so the words are typed out in
// Arabic. They are compared without their marks (bareOf), so a teacher may write them with or without.

// interrogatives are the tools of istifham. هَلْ always asks; the others ask only in a sentence that ends with a
// question mark, as مَا and مَنْ have other uses.
var (
	alwaysAsking  = wordsOf("هَلْ")
	interrogative = wordsOf("هَلْ مَا مَاذَا مَنْ مَتَى أَيْنَ كَيْفَ كَمْ أَيُّ أَيَّ أَيِّ أَنَّى أَيَّانَ لِمَاذَا")
)

// The tools of nida', tamanni and tarajji.
var (
	vocatives = wordsOf("يَا أَيُّهَا أَيَّتُهَا")
	wishing   = wordsOf("لَيْتَ لَيْتَنِي لَيْتَهُ لَيْتَهَا لَيْتَهُمْ")
	hoping    = wordsOf("لَعَلَّ لَعَلَّنِي لَعَلَّهُ لَعَلَّهَا لَعَلَّكُمْ لَعَلَّهُمْ لَعَلَّنَا")
)

// The tools of taukid a sentence is emphasised with: إِنَّ and أَنَّ with the pronouns written on them, قَدْ before a
// past verb, the oath, and أَلَا of warning. The lam of ibtida' (لَقَائِمٌ) and the nun of taukid are read from the
// marks.
var (
	inna = wordsOf("إِنَّ إِنَّهُ إِنَّهَا إِنَّهُمْ إِنَّهُنَّ إِنَّكَ إِنَّكِ إِنَّكُمْ إِنِّي إِنَّنِي " +
		"إِنَّا إِنَّنَا أَنَّ أَنَّهُ أَنَّهَا")
	qad         = wordsOf("قَدْ")
	laqad       = wordsOf("لَقَدْ")
	oaths       = wordsOf("وَاللَّهِ تَاللَّهِ لَعَمْرِي")
	warnings    = wordsOf("أَلَا أَمَا")
	withoutMark = wordsOf("إِنْ أَنْ")
)

// The tools of qasr: إِنَّمَا, and a negation before إِلَّا.
var (
	innama    = wordsOf("إِنَّمَا")
	illa      = wordsOf("إِلَّا")
	negations = wordsOf("مَا لَا لَيْسَ لَمْ لَنْ إِنْ")
	negation  = wordsOf("لَا")
	// joining are the conjunctions written apart that a nahy may follow: صَدِّقْ أَوْ لَا تُصَدِّقْ.
	joining = wordsOf("أَوْ ثُمَّ")
)

// The tools of tasybih written as words of their own; كَـ before the article is read from the word (كَالْبَحْرِ).
// شِبْه is left out: it is mostly part of a term (شِبْهُ جَزِيرَةٍ، شِبْهُ جُمْلَةٍ).
var similes = wordsOf("كَأَنَّ كَأَنَّهُ كَأَنَّهَا كَأَنَّهُمْ كَأَنَّكَ كَأَنَّنِي " +
	"مِثْلُ مِثْلَ مِثْلِ كَمِثْلِ يُشْبِهُ تُشْبِهُ أَشْبَهَ يُحَاكِي يُمَاثِلُ")

// particles are the small words badi' does not compare: prepositions, conjunctions, pronouns and demonstratives.
var particles = wordsOf("مِنْ إِلَى عَنْ عَلَى فِي حَتَّى مَعَ أَوْ أَمْ ثُمَّ بَلْ لَكِنْ " +
	"هُوَ هِيَ هُمْ أَنَا نَحْنُ أَنْتَ أَنْتِ أَنْتُمْ هَذَا هَذِهِ ذَلِكَ تِلْكَ الَّذِي الَّتِي الَّذِينَ " +
	"كَانَ لَهُ لَهَا لَكَ بِهِ إِلَخ إِذْ أَلْ أَمْسِ")

// The tools of tibaq salb: a negation before the same word said once without it (يَعْلَمُونَ، لَا يَعْلَمُونَ).
var negatingWords = wordsOf("لَا مَا لَمْ لَنْ لَيْسَ")

// opposites are pairs of words of opposite meaning, for tibaq, one pair a line. Each word is compared without the
// article and the letters joined before it.
const opposites = `
لَيْل نَهَار
صَبَاح مَسَاء
سَمَاء أَرْض
حَيَاة مَوْت
حَيّ مَيِّت
أَحْيَا أَمَاتَ
يُحْيِي يُمِيتُ
خَيْر شَرّ
حَقّ بَاطِل
صِدْق كَذِب
صَادِق كَاذِب
نُور ظَلَام
نُور ظُلُمَات
أَبْيَض أَسْوَد
بَيْضَاء سَوْدَاء
كَبِير صَغِير
طَوِيل قَصِير
قَرِيب بَعِيد
غَنِيّ فَقِير
قَوِيّ ضَعِيف
سَهْل صَعْب
حَارّ بَارِد
جَدِيد قَدِيم
أَوَّل آخِر
ظَاهِر بَاطِن
يَمِين شِمَال
فَوْق تَحْت
شَرْق غَرْب
دَخَلَ خَرَجَ
جَاءَ ذَهَبَ
ضَحِكَ بَكَى
يَضْحَكُ يَبْكِي
أَضْحَكَ أَبْكَى
فَرَح حُزْن
سَعِيد شَقِيّ
جَنَّة نَار
عِزّ ذُلّ
تُعِزُّ تُذِلُّ
عِلْم جَهْل
عَالِم جَاهِل
أَيْقَاظ رُقُود
سِرّ جَهْر
سِرًّا عَلَانِيَة
حَلَال حَرَام
صِحَّة مَرَض
ذَكَر أُنْثَى
رَفَعَ وَضَعَ
كَثِير قَلِيل
مُؤْمِن كَافِر
إِيمَان كُفْر
هُدًى ضَلَال
شِتَاء صَيْف
دُنْيَا آخِرَة
أَمْس غَد
قِيَام قُعُود
غَيْب شَهَادَة
يَبْسُطُ يَقْدِرُ
مُنْفِق مُمْسِك
`

// wordsOf is the set of the words of a text, one per space: each without its marks, with its letters and marks as
// the table writes it, so that a word written with other vowels (مَثَلٌ, not مِثْلُ) is not taken for it.
func wordsOf(text string) map[string][]arabic.Letter {
	set := map[string][]arabic.Letter{}
	for _, word := range strings.Fields(text) {
		set[plainOf(word)] = arabic.Split(word)
	}
	return set
}

// oppositeOf is each word of the table of opposites with the word opposite it.
var oppositeOf = func() map[string]string {
	pairs := map[string]string{}
	for line := range strings.Lines(opposites) {
		words := strings.Fields(line)
		if len(words) != 2 {
			continue
		}
		one, other := bareOf(words[0]), bareOf(words[1])
		pairs[one], pairs[other] = other, one
	}
	return pairs
}()
