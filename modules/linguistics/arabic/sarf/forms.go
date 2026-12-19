package sarf

// Forms conjugates a verb with the nouns made from it but without the notes and the forms built on top (the line, the
// emphatic nun), for a caller that only needs the words. A bare verb read from its passive gives only the passive.
func Forms(verb Verb) (Table, error) {
	table, err := conjugateTable(verb)
	if err != nil {
		return Table{}, err
	}
	if verb.Kind == "" {
		verb.Kind = Sound
	}
	verb.addNouns(&table)
	if verb.ActiveUnknown {
		verb.keepPassiveOnly(&table)
	}
	return table, nil
}
