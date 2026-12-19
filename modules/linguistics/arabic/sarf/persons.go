package sarf

// PersonKey names a person of the verb by its person (1, 2, 3), gender (m, f) and number (s, d, p): "3ms" is he.
type PersonKey string

// The fourteen persons of the past and the present; the imperative has the six of the second person.
const (
	ThirdMasculineSingular  PersonKey = "3ms"
	ThirdMasculineDual      PersonKey = "3md"
	ThirdMasculinePlural    PersonKey = "3mp"
	ThirdFeminineSingular   PersonKey = "3fs"
	ThirdFeminineDual       PersonKey = "3fd"
	ThirdFemininePlural     PersonKey = "3fp"
	SecondMasculineSingular PersonKey = "2ms"
	SecondMasculineDual     PersonKey = "2md"
	SecondMasculinePlural   PersonKey = "2mp"
	SecondFeminineSingular  PersonKey = "2fs"
	SecondFeminineDual      PersonKey = "2fd"
	SecondFemininePlural    PersonKey = "2fp"
	FirstSingular           PersonKey = "1s"
	FirstPlural             PersonKey = "1p"
)

// Person is who does it, in the order sarf tables list them.
type Person struct {
	Key    PersonKey `json:"key"`
	Arabic string    `json:"arabic"`
}

// Persons are the fourteen of the past and the present. This is the table a teacher reads, so the pronouns stay in
// Arabic.
var Persons = []Person{
	{ThirdMasculineSingular, "هُوَ"}, {ThirdMasculineDual, "هُمَا"}, {ThirdMasculinePlural, "هُمْ"},
	{ThirdFeminineSingular, "هِيَ"}, {ThirdFeminineDual, "هُمَا"}, {ThirdFemininePlural, "هُنَّ"},
	{SecondMasculineSingular, "أَنْتَ"}, {SecondMasculineDual, "أَنْتُمَا"}, {SecondMasculinePlural, "أَنْتُمْ"},
	{SecondFeminineSingular, "أَنْتِ"}, {SecondFeminineDual, "أَنْتُمَا"}, {SecondFemininePlural, "أَنْتُنَّ"},
	{FirstSingular, "أَنَا"}, {FirstPlural, "نَحْنُ"},
}

// secondPersons are the persons spoken to, who take the imperative and the prohibition, in the order of Persons.
var secondPersons = Persons[firstSecondPerson : firstSecondPerson+secondPersonCount]

// Where the second persons are in Persons.
const (
	firstSecondPerson = 6
	secondPersonCount = 6
)

// secondPersonKeys are the keys of secondPersons.
var secondPersonKeys = func() []PersonKey {
	keys := make([]PersonKey, len(secondPersons))
	for index, person := range secondPersons {
		keys[index] = person.Key
	}
	return keys
}()
