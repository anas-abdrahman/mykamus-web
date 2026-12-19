package sarf

// forEachWord rewrites every form of the table.
func (table *Table) forEachWord(rewrite func(string) string) {
	for _, cells := range [][]Cell{table.Past, table.Present, table.Imperative, table.PassivePast, table.PassivePresent} {
		for index := range cells {
			cells[index].Text = rewrite(cells[index].Text)
		}
	}
	table.Active, table.Passive, table.Noun = rewrite(table.Active), rewrite(table.Passive), rewrite(table.Noun)
}

// Cell is one form and who it is for.
type Cell struct {
	Person Person `json:"person"`
	Text   string `json:"text"`
}

// Table is a verb conjugated.
type Table struct {
	Form int `json:"form"`
	// Category names the form as sarf books do ("Thulathi mazid, two letters added"), and Bab the bab of a bare verb (نَصَرَ).
	Category   string `json:"category"`
	Bab        string `json:"bab,omitempty"`
	Kind       string `json:"kind"`
	Root       string `json:"root"`
	Past       []Cell `json:"past"`
	Present    []Cell `json:"present"`
	Imperative []Cell `json:"imperative"`
	// Subjunctive is the present after لَنْ (mansub), Jussive after لَمْ (majzum), and Prohibition is لَا with the
	// jussive of the second person (nahi).
	Subjunctive []Cell `json:"subjunctive"`
	Jussive     []Cell `json:"jussive"`
	Prohibition []Cell `json:"prohibition"`
	// PassivePast and PassivePresent are the passive (majhul): كُتِبَ، يُكْتَبُ. Empty for form 7, which has none.
	PassivePast    []Cell `json:"passive_past"`
	PassivePresent []Cell `json:"passive_present"`
	// Pattern is the verb weighed with ف ع ل (its wazan and bab): فَعَلَ - يَفْعُلُ.
	Pattern string `json:"pattern"`
	// Place is the noun of place and time (مَكْتَب), Instance the noun of once (ضَرْبَة), Manner the noun of manner
	// (جِلْسَة), Elative and ElativeFeminine the noun of preference (أَكْبَر، كُبْرَى). Empty where no rule makes one.
	Place           string `json:"place"`
	MimiMasdar      string `json:"mimi_masdar"`
	Instance        string `json:"instance"`
	Manner          string `json:"manner"`
	Elative         string `json:"elative"`
	ElativeFeminine string `json:"elative_feminine"`
	// Notes say, in plain Malay, why the verb is conjugated as it is, with examples from this table.
	Notes []Note `json:"notes"`

	// Emphatic is the present and the imperative with the emphatic nun (لَيَكْتُبَنَّ، اُكْتُبَنَّ).
	Emphatic Emphatic `json:"emphatic"`

	// ActiveForms and PassiveForms are the participles for one, two and many, men and women.
	ActiveForms  *Declension `json:"active_forms,omitempty"`
	PassiveForms *Declension `json:"passive_forms,omitempty"`

	// Wonder is the verb of wonder (مَا أَكْرَمَهُ، أَكْرِمْ بِهِ), said only of a meaning that can be more or less.
	Wonder *Wonder `json:"wonder,omitempty"`

	// Line is the tasrif istilahi, one word after the other.
	Line []Part `json:"line,omitempty"`

	// PhraseVerb is set when the headword is a verb with what goes with it (اِبْتَعَدَ (عن)، اِتَّسَعَ لِـ): the words
	// read as the verb this table is of.
	PhraseVerb string `json:"phrase_verb,omitempty"`

	// Majhul says the headword is written in the passive; ActiveUnknown that only the passive can be shown.
	Majhul        bool `json:"majhul,omitempty"`
	ActiveUnknown bool `json:"active_unknown,omitempty"`
	// Active is the active participle (ism fa'il), Passive the passive one (ism maf'ul), Noun the verbal noun (masdar).
	// Noun is empty for form 1: its verbal nouns are learnt by hearing, not made by a rule. Passive is empty when it
	// depends on a root letter the dictionary does not show.
	Active  string `json:"active"`
	Passive string `json:"passive"`
	Noun    string `json:"noun"`
}
