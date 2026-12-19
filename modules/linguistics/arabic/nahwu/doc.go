// Package nahwu reads Arabic sentences by the rules of nahwu: the i'rab of each word, its place in the sentence, its
// case and the sign that shows it, as a kitab writes it and explained in Malay. It covers levels 1 to 3 of
// pelan-nahwu.md (mubtada' and khabar; fi'il, fa'il and maf'ul bih; huruf jar and idhafah), finds verbs with the
// dictionary's conjugations (package wordforms), and suggests for a teacher to confirm. Like every engine it follows
// the engine contract, uses only its own rules and data, and calls nothing a mistake it is not sure of.
package nahwu
