package morphology

import (
	"slices"
	"testing"
)

// Words built from a root and affixes as Malay writes them, by Tatabahasa Dewan.
func TestBuild(t *testing.T) {
	meN, peN := Affixes{Prefix: PrefixMeN}, Affixes{Prefix: PrefixPeN}
	for _, expected := range []struct {
		root    string
		affixes Affixes
		want    string
	}{
		// meN- before each first letter, and the letters it swallows.
		{"baca", meN, "membaca"}, {"fitnah", meN, "memfitnah"}, {"pukul", meN, "memukul"},
		{"didik", meN, "mendidik"}, {"cari", meN, "mencari"}, {"jual", meN, "menjual"}, {"tulis", meN, "menulis"},
		{"syukur", Affixes{Prefix: PrefixMeN, Suffix: SuffixI}, "mensyukuri"}, {"sapu", meN, "menyapu"},
		{"gubah", meN, "menggubah"}, {"hantar", meN, "menghantar"}, {"kira", meN, "mengira"}, {"ubah", meN, "mengubah"},
		{"lihat", meN, "melihat"}, {"masak", meN, "memasak"}, {"nanti", meN, "menanti"}, {"rasa", meN, "merasa"},
		{"warna", meN, "mewarna"}, {"nyanyi", meN, "menyanyi"},
		// A root of one syllable, a borrowed cluster, and the roots that keep their first letter.
		{"cat", meN, "mengecat"}, {"bom", peN, "pengebom"}, {"proses", meN, "memproses"},
		{"kritik", meN, "mengkritik"}, {"struktur", meN, "menstruktur"}, {"punya", Affixes{Prefix: PrefixMeN, Suffix: SuffixI}, "mempunyai"},
		{"kaji", meN, "mengkaji"}, {"percaya", Affixes{Prefix: PrefixMeN, Suffix: SuffixI}, "mempercayai"},
		// peN- like meN-.
		{"sakit", peN, "penyakit"}, {"tulis", peN, "penulis"}, {"baca", peN, "pembaca"}, {"nyanyi", peN, "penyanyi"},
		{"umum", Affixes{Prefix: PrefixPeN, Suffix: SuffixAn}, "pengumuman"},
		// ber-, ter- and per- lose their r.
		{"kerja", Affixes{Prefix: PrefixBer}, "bekerja"}, {"rehat", Affixes{Prefix: PrefixBer}, "berehat"},
		{"terbang", Affixes{Prefix: PrefixBer, Suffix: SuffixAn}, "beterbangan"}, {"rasa", Affixes{Prefix: PrefixTer}, "terasa"},
		{"percaya", Affixes{Prefix: PrefixTer}, "tepercaya"}, {"kerja", Affixes{Prefix: PrefixPer, Suffix: SuffixAn}, "pekerjaan"},
		{"main", Affixes{Prefix: PrefixBer}, "bermain"}, {"tanya", Affixes{Prefix: PrefixPer, Suffix: SuffixAn}, "pertanyaan"},
		// The irregular ones.
		{"ajar", Affixes{Prefix: PrefixBer}, "belajar"}, {"ajar", Affixes{Prefix: PrefixPe}, "pelajar"},
		{"ajar", Affixes{Prefix: PrefixPer, Suffix: SuffixAn}, "pelajaran"}, {"ajar", meN, "mengajar"},
		{"tahu", Affixes{Prefix: PrefixMeN, Suffix: SuffixI}, "mengetahui"}, {"tahu", Affixes{Prefix: PrefixPeN, Suffix: SuffixAn}, "pengetahuan"},
		// memper-, diper-, the circumfixes and the endings.
		{"baik", Affixes{Prefix: PrefixMemper, Suffix: SuffixI}, "memperbaiki"},
		{"kenal", Affixes{Prefix: PrefixDiper, Suffix: SuffixKan}, "diperkenalkan"},
		{"aman", Affixes{Prefix: PrefixKe, Suffix: SuffixAn, Possessive: PossessiveNya}, "keamanannya"},
		{"tulis", Affixes{Prefix: PrefixMeN, Particle: ParticleLah}, "menulislah"},
		{"buku", Affixes{Possessive: PossessiveNya, Particle: ParticleKah}, "bukunyakah"},
		{"makan", Affixes{Suffix: SuffixAn}, "makanan"}, {"tulis", Affixes{Prefix: PrefixDi}, "ditulis"},
	} {
		if got := Build(expected.root, expected.affixes).Word; got != expected.want {
			t.Errorf("%s with %s: %s, want %s", expected.root, expected.affixes, got, expected.want)
		}
	}
}

// Each word says, in Malay, which rules wrote it.
func TestBuildExplains(t *testing.T) {
	built := Build("tulis", Affixes{Prefix: PrefixMeN, Suffix: SuffixKan})
	rules := []string{}
	for _, step := range built.Steps {
		rules = append(rules, string(step.Rule))
	}
	if built.Word != "menuliskan" || !slices.Equal(rules, []string{string(RuleParts), string(RuleNasal), string(RuleNasalDrops)}) {
		t.Fatalf("got %s %v", built.Word, rules)
	}
	if want := "menuliskan = meN- + tulis + -kan."; built.Steps[0].Explanation != want {
		t.Errorf("got %q, want %q", built.Steps[0].Explanation, want)
	}
	if want := "t luluh: meN- + tulis menjadi menulis."; built.Steps[2].Explanation != want {
		t.Errorf("got %q, want %q", built.Steps[2].Explanation, want)
	}
	if plain := Build("rumah", Affixes{}); plain.Word != "rumah" || len(plain.Steps) != 0 {
		t.Errorf("a root alone: got %+v", plain)
	}
}

func TestSyllables(t *testing.T) {
	for word, want := range map[string]int{"cat": 1, "bom": 1, "pantai": 2, "pulau": 2, "dia": 2, "tulis": 2, "kerja": 2} {
		if got := syllables(word); got != want {
			t.Errorf("%s: %d syllables, want %d", word, got, want)
		}
	}
}
