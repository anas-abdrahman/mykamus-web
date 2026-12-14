package sarf

// Forms conjugates a verb without the nouns of place and manner, the patterns and the notes, for a caller that only
// needs the words themselves. A bare verb read from its passive gives only the passive.
func Forms(verb Verb) (Table, error) {
	table, err := conjugateTable(verb)
	if err != nil {
		return Table{}, err
	}
	if verb.ActiveUnknown {
		table.keepPassiveOnly()
	}
	return table, nil
}
