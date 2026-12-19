package spelling

import (
	"strings"

	"app/modules/linguistics/english/morphology"
)

// This file holds what the English spelling engine checks against: the misspellings learners often write, and the
// American spellings whose British form MyKamus uses, as Malaysian schools do. They are tables a teacher reads and adds
// to, so the words are written out. A spelling both countries use in different senses (program, meter, tire, check,
// practice, license, draft) is left out: only the sense tells which is meant.

// misspellingTable is each misspelling and the right word.
const misspellingTable = `
recieve receive
recieved received
beleive believe
definately definitely
seperate separate
seperately separately
occured occurred
occurence occurrence
accomodate accommodate
accomodation accommodation
untill until
tommorow tomorrow
tommorrow tomorrow
begining beginning
goverment government
enviroment environment
neccessary necessary
necesary necessary
embarass embarrass
adress address
acheive achieve
arguement argument
calender calendar
commitee committee
existance existence
grammer grammar
independant independent
knowlege knowledge
libary library
ocassion occasion
occassion occasion
posession possession
reccomend recommend
recomend recommend
suceed succeed
truely truly
wierd weird
wich which
writting writing
diffrent different
becuase because
freind friend
realy really
finaly finally
buisness business
thier their
beautifull beautiful
succesful successful
sucessful successful
publically publicly
apparantly apparently
foriegn foreign
harrass harass
immediatly immediately
interupt interrupt
maintainance maintenance
millenium millennium
mispell misspell
noticable noticeable
persue pursue
posible possible
rythm rhythm
tounge tongue
vaccum vacuum
dissapoint disappoint
dissapear disappear
disapear disappear
excercise exercise
hygeine hygiene
paralell parallel
relevent relevant
temperture temperature
tomatos tomatoes
potatos potatoes
`

// americanTable is each American spelling and its British form, written as the base; their inflections are worked out
// by the morphology engine (colors, organized, traveling).
const americanTable = `
color colour
favor favour
honor honour
labor labour
neighbor neighbour
behavior behaviour
humor humour
rumor rumour
flavor flavour
harbor harbour
odor odour
vapor vapour
tumor tumour
endeavor endeavour
armor armour
savior saviour
vigor vigour
center centre
theater theatre
fiber fibre
liter litre
defense defence
offense offence
pretense pretence
catalog catalogue
analog analogue
gray grey
aluminum aluminium
jewelry jewellery
pajamas pyjamas
mustache moustache
plow plough
cozy cosy
mold mould
fulfill fulfil
enroll enrol
skillful skilful
willful wilful
installment instalment
enrollment enrolment
fulfillment fulfilment
aging ageing
traveler traveller
organize organise
realize realise
recognize recognise
apologize apologise
criticize criticise
emphasize emphasise
summarize summarise
memorize memorise
prioritize prioritise
specialize specialise
minimize minimise
maximize maximise
utilize utilise
finalize finalise
symbolize symbolise
sympathize sympathise
visualize visualise
authorize authorise
civilize civilise
modernize modernise
categorize categorise
characterize characterise
standardize standardise
mobilize mobilise
socialize socialise
familiarize familiarise
analyze analyse
paralyze paralyse
organization organisation
realization realisation
civilization civilisation
globalization globalisation
specialization specialisation
authorization authorisation
modernization modernisation
standardization standardisation
`

// The tables read once into maps by the word written wrongly.
var (
	misspellings = readPairs(misspellingTable)
	americans    = withInflections(readPairs(americanTable))
)

// readPairs reads a table of pairs, one to a line, the wrong word and the right one.
func readPairs(table string) map[string]string {
	pairs := map[string]string{}
	for line := range strings.Lines(table) {
		if fields := strings.Fields(line); len(fields) == 2 {
			pairs[fields[0]] = fields[1]
		}
	}
	return pairs
}

// withInflections adds to pairs of base words the pairs of their inflections that are written differently: colors
// and colours, organized and organised, traveled and travelled.
func withInflections(bases map[string]string) map[string]string {
	pairs := map[string]string{}
	for american, british := range bases {
		pairs[american] = british
		for _, form := range []morphology.Form{morphology.FormThirdPerson, morphology.FormPast,
			morphology.FormPresentParticiple} {
			wrong, right := morphology.Inflect(american, form).Word, morphology.Inflect(british, form).Word
			if wrong != right {
				pairs[wrong] = right
			}
		}
	}
	return pairs
}
