package morphology

import "strings"

// Prefix is a Malay prefix (awalan) as grammar books name it: meN- stands for all its forms, mem-, men-, meng-, meny-,
// menge- and me-, and peN- for pem-, pen-, peng-, peny-, penge- and pe-.
type Prefix string

const (
	NoPrefix     Prefix = ""
	PrefixMeN    Prefix = "meN-"
	PrefixDi     Prefix = "di-"
	PrefixBer    Prefix = "ber-"
	PrefixTer    Prefix = "ter-"
	PrefixPeN    Prefix = "peN-"
	PrefixPer    Prefix = "per-"
	PrefixPe     Prefix = "pe-"
	PrefixKe     Prefix = "ke-"
	PrefixSe     Prefix = "se-"
	PrefixMemper Prefix = "memper-"
	PrefixDiper  Prefix = "diper-"
)

// Suffix is a Malay suffix (akhiran) that makes a new word: a prefix with one makes a circumfix (apitan), ke-…-an.
type Suffix string

const (
	NoSuffix  Suffix = ""
	SuffixKan Suffix = "-kan"
	SuffixI   Suffix = "-i"
	SuffixAn  Suffix = "-an"
)

// Possessive is a pronoun written onto the end of a word (enklitik): bukunya, rumahku.
type Possessive string

const (
	NoPossessive  Possessive = ""
	PossessiveNya Possessive = "-nya"
	PossessiveKu  Possessive = "-ku"
	PossessiveMu  Possessive = "-mu"
)

// Particle is a particle written onto the end of a word, after any possessive (partikel): pergilah, bukunyakah.
type Particle string

const (
	NoParticle  Particle = ""
	ParticleLah Particle = "-lah"
	ParticleKah Particle = "-kah"
	ParticlePun Particle = "-pun"
	ParticleTah Particle = "-tah"
)

// Affixes are what is put onto a root to make a word, in the order they are written around it.
type Affixes struct {
	Prefix     Prefix
	Suffix     Suffix
	Possessive Possessive
	Particle   Particle
}

// String names the affixes as grammar books do, one after the other: "meN- -kan", "ke- -an -nya".
func (affixes Affixes) String() string {
	names := []string{}
	for _, name := range []string{string(affixes.Prefix), string(affixes.Suffix), string(affixes.Possessive),
		string(affixes.Particle)} {
		if name != "" {
			names = append(names, name)
		}
	}
	return strings.Join(names, " ")
}

// prefixes are the prefixes in the order a word is tried against them: where two write a word alike, the first is
// the one grammar books name. peN-…-an comes before per-…-an, as perampasan is of merampas.
var prefixes = []Prefix{NoPrefix, PrefixMeN, PrefixDi, PrefixBer, PrefixTer, PrefixPeN, PrefixPer, PrefixPe, PrefixKe,
	PrefixSe, PrefixMemper, PrefixDiper}

// suffixesOf are the suffixes each prefix goes with. meN-, di- and ter- make verbs and take -kan or -i; peN- and ke-
// make nouns and take -an; per- goes with a suffix, and se- and pe- with none.
var suffixesOf = map[Prefix][]Suffix{
	NoPrefix:     {NoSuffix, SuffixKan, SuffixAn},
	PrefixMeN:    {NoSuffix, SuffixKan, SuffixI},
	PrefixDi:     {NoSuffix, SuffixKan, SuffixI},
	PrefixBer:    {NoSuffix, SuffixKan, SuffixAn},
	PrefixTer:    {NoSuffix, SuffixKan, SuffixI},
	PrefixPeN:    {NoSuffix, SuffixAn},
	PrefixPer:    {SuffixAn, SuffixKan, SuffixI},
	PrefixPe:     {NoSuffix},
	PrefixKe:     {NoSuffix, SuffixAn},
	PrefixSe:     {NoSuffix},
	PrefixMemper: {NoSuffix, SuffixKan, SuffixI},
	PrefixDiper:  {NoSuffix, SuffixKan, SuffixI},
}

// possessives and particles are the endings a word may carry after its affixes.
var (
	possessives = []Possessive{NoPossessive, PossessiveNya, PossessiveKu, PossessiveMu}
	particles   = []Particle{NoParticle, ParticleLah, ParticleKah, ParticlePun, ParticleTah}
)

// written is an affix as it is written onto a word, without the hyphen that names it.
func written[Affix ~string](affix Affix) string { return strings.Trim(string(affix), "-") }
