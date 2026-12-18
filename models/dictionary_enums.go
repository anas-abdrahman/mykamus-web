package models

// RelationType is how one word is related to another, as the relation types of the language data name it. The first
// word is the type of the second: "the first is a plural of the second".
type RelationType string

const (
	RelationSynonym     RelationType = "synonym"
	RelationAntonym     RelationType = "antonym"
	RelationRelated     RelationType = "related"
	RelationDerivedFrom RelationType = "derived_from"
	RelationFeminineOf  RelationType = "feminine_of"
	RelationPluralOf    RelationType = "plural_of"
	RelationBroader     RelationType = "broader"
	RelationCollocation RelationType = "collocation"
)

// RelationTypes are all the relations someone can record.
func RelationTypes() []RelationType {
	return []RelationType{
		RelationSynonym, RelationAntonym, RelationRelated, RelationDerivedFrom, RelationFeminineOf, RelationPluralOf,
		RelationBroader, RelationCollocation,
	}
}
