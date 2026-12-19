package editorial

import (
	"testing"

	"app/models"
)

func TestMergeKeepsEverythingInTheFirst(t *testing.T) {
	merged := Merge([]models.Content{
		{Arabic: "أ", Form: "ب، ج", Malay: "satu"},
		{Arabic: "أ", Form: "ج، د", Plural: "ه", Malay: "satu", Examples: []models.Example{{Arabic: "مثال"}}},
	})
	if keep := merged[0]; keep.Form != "ب، ج، د" || keep.Plural != "ه" || len(keep.Examples) != 1 || keep.Hidden {
		t.Errorf("kept = %+v", keep)
	}
	if !merged[1].Hidden {
		t.Error("the repeat is still shown")
	}
}
