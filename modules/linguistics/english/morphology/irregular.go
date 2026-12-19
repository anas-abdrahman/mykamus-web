package morphology

import "strings"

// This file holds the words English inflects against its rules, as dictionaries of British English give them. They
// are tables a teacher reads and adds to, so the words are written out. Where British English allows two forms, the
// one it prefers comes first (learnt before learned); every form is read, the first is the one generated.

// alternative separates the forms British English allows for one place of a word.
const alternative = "/"

// irregularVerbTable is each irregular verb: its base, past and past participle.
const irregularVerbTable = `
arise arose arisen
awake awoke awoken
be was/were been
bear bore borne
beat beat beaten
become became become
begin began begun
bend bent bent
bet bet bet
bind bound bound
bite bit bitten
bleed bled bled
blow blew blown
break broke broken
breed bred bred
bring brought brought
broadcast broadcast broadcast
build built built
burn burnt/burned burnt/burned
burst burst burst
buy bought bought
catch caught caught
choose chose chosen
cling clung clung
come came come
cost cost cost
creep crept crept
cut cut cut
deal dealt dealt
dig dug dug
do did done
draw drew drawn
dream dreamt/dreamed dreamt/dreamed
drink drank drunk
drive drove driven
dwell dwelt/dwelled dwelt/dwelled
eat ate eaten
fall fell fallen
feed fed fed
feel felt felt
fight fought fought
find found found
flee fled fled
fling flung flung
fly flew flown
forbid forbade forbidden
forecast forecast forecast
foresee foresaw foreseen
forget forgot forgotten
forgive forgave forgiven
freeze froze frozen
get got got
give gave given
go went gone
grind ground ground
grow grew grown
hang hung hung
have had had
hear heard heard
hide hid hidden
hit hit hit
hold held held
hurt hurt hurt
keep kept kept
kneel knelt/kneeled knelt/kneeled
know knew known
lay laid laid
lead led led
lean leant/leaned leant/leaned
leap leapt/leaped leapt/leaped
learn learnt/learned learnt/learned
leave left left
lend lent lent
let let let
lie lay lain
light lit/lighted lit/lighted
lose lost lost
make made made
mean meant meant
meet met met
mislead misled misled
mistake mistook mistaken
misunderstand misunderstood misunderstood
overcome overcame overcome
overtake overtook overtaken
pay paid paid
prove proved proved/proven
put put put
quit quit quit
read read read
rid rid rid
ride rode ridden
ring rang rung
rise rose risen
run ran run
say said said
see saw seen
seek sought sought
sell sold sold
send sent sent
set set set
sew sewed sewn/sewed
shake shook shaken
shed shed shed
shine shone shone
shoot shot shot
show showed shown/showed
shrink shrank shrunk
shut shut shut
sing sang sung
sink sank sunk
sit sat sat
sleep slept slept
slide slid slid
smell smelt/smelled smelt/smelled
sow sowed sown/sowed
speak spoke spoken
speed sped sped
spell spelt/spelled spelt/spelled
spend spent spent
spill spilt/spilled spilt/spilled
spin spun spun
spit spat spat
split split split
spoil spoilt/spoiled spoilt/spoiled
spread spread spread
spring sprang sprung
stand stood stood
steal stole stolen
stick stuck stuck
sting stung stung
stink stank stunk
stride strode stridden
strike struck struck
strive strove striven
swear swore sworn
sweep swept swept
swell swelled swollen
swim swam swum
swing swung swung
take took taken
teach taught taught
tear tore torn
tell told told
think thought thought
throw threw thrown
thrust thrust thrust
tread trod trodden
understand understood understood
undertake undertook undertaken
upset upset upset
wake woke woken
wear wore worn
weave wove woven
weep wept wept
win won won
wind wound wound
withdraw withdrew withdrawn
write wrote written
`

// irregularPresents are the verbs whose present for he, she and it does not follow the rules.
var irregularPresents = map[string]string{"be": "is", "have": "has"}

// irregularNounTable is each noun whose plural does not follow the rules: its singular and plural. A noun written the
// same in both is a plural of its own.
const irregularNounTable = `
man men
woman women
child children
person people
foot feet
tooth teeth
goose geese
mouse mice
louse lice
ox oxen
sheep sheep
deer deer
fish fish
species species
series series
aircraft aircraft
salmon salmon
analysis analyses
basis bases
crisis crises
diagnosis diagnoses
hypothesis hypotheses
oasis oases
parenthesis parentheses
synopsis synopses
thesis theses
criterion criteria
phenomenon phenomena
cactus cacti/cactuses
fungus fungi
nucleus nuclei
radius radii
stimulus stimuli
syllabus syllabuses/syllabi
bacterium bacteria
curriculum curricula
datum data
medium media/mediums
memorandum memoranda/memorandums
appendix appendices/appendixes
index indexes/indices
matrix matrices
vertex vertices
`

// irregularAdjectiveTable is each adjective or adverb compared against the rules: its base, comparative and
// superlative.
const irregularAdjectiveTable = `
good better best
well better best
bad worse worst
ill worse worst
far further/farther furthest/farthest
little less least
much more most
many more most
old older/elder oldest/eldest
`

// The spellings of the rules that hold for some words only.
var (
	// oNouns are the nouns in -o after a consonant that take -es in the plural; the others take -s (photos, pianos).
	oNouns = wordSet("potato tomato hero echo veto torpedo embargo volcano mosquito domino")
	// fNouns are the nouns in -f or -fe whose plural is in -ves; the others take -s (roofs, beliefs, chiefs).
	fNouns = wordSet("knife wife life leaf half wolf shelf calf loaf thief self elf sheaf")
	// stressedLast are verbs of more than one syllable stressed on the last, so their last consonant is doubled
	// before -ed and -ing (began, preferred): spelling alone does not show the stress.
	stressedLast = wordSet("begin prefer refer confer defer infer deter admit commit omit permit submit transmit " +
		"emit occur recur incur concur control patrol compel expel propel repel regret forget upset equip " +
		"transfer forbid outwit")
	// ckVerbs end in -c, which is written -ck before -ed, -ing and -er (panicked, picnicking).
	ckVerbs = wordSet("panic picnic mimic traffic frolic")
	// doublesInBritish are words not stressed on the last syllable whose last consonant British English still
	// doubles (worshipped, kidnapped, programmed).
	doublesInBritish = wordSet("worship kidnap handicap program format diagram humbug")
	// eitherDoubling are words British English writes both ways, with one consonant first (focused or focussed).
	eitherDoubling = wordSet("focus benefit bias combat")
	// acceptedRegular are regular forms of irregular words that are right too, in another sense or as British
	// English allows: lied (told a lie), hanged (put to death), shined (polished), persons, fishes, littler.
	acceptedRegular = wordSet("lied hanged shined speeded weaved costed broadcasted forecasted leaved betted " +
		"quitted strived bended spitted winded ridded waked persons fishes mans foots mouses datums littler littlest")
	// keepsLongE are words that keep their final e before -ing, to be read as they are said or told apart from
	// another word: ageing (British), singeing (not singing), queueing.
	keepsLongE = wordSet("age singe queue")
	// keepsSingleL are words in -l that British English still writes with one l before -ed and -ing.
	keepsSingleL = wordSet("parallel")
	// standalone are irregular forms that are also words of their own (left is kiri, saw a gergaji, ground tanah,
	// rose a bunga, data and media nouns of their own), and the forms of be, have and do, which nearly every meaning
	// uses. A search keeps them as they are: leave must not find "kiri: left", nor have every meaning that says has.
	standalone = wordSet("left found saw ground felt wound bound rose fell bit lit spoke stole bore lay data media " +
		"is was were been has had does did")
	// doubledEndings are the few words that double a final s or z before -es, as dictionaries write them (quizzes).
	doubledEndings = wordSet("quiz whiz")
)

// irregularVerb is the past and past participle of a verb that does not follow the rules, each with its forms.
type irregularVerb struct {
	past, participle []string
}

// The tables read once into maps by word.
var (
	irregularVerbs = readTable(irregularVerbTable, func(forms [][]string) irregularVerb {
		return irregularVerb{forms[1], forms[2]}
	})
	irregularNouns      = readTable(irregularNounTable, func(forms [][]string) []string { return forms[1] })
	irregularAdjectives = readTable(irregularAdjectiveTable, func(forms [][]string) [2][]string {
		return [2][]string{forms[1], forms[2]}
	})
)

// readTable reads a table of words, one word to a line with its forms after it, each form with its alternatives.
func readTable[Value any](table string, value func(forms [][]string) Value) map[string]Value {
	values := map[string]Value{}
	for line := range strings.Lines(table) {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		forms := make([][]string, len(fields))
		for index, field := range fields {
			forms[index] = strings.Split(field, alternative)
		}
		values[fields[0]] = value(forms)
	}
	return values
}

// wordSet is a set of the words written in text, separated by spaces.
func wordSet(text string) map[string]bool {
	set := map[string]bool{}
	for _, word := range strings.Fields(text) {
		set[word] = true
	}
	return set
}
