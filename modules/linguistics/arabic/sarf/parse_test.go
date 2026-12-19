package sarf

import (
	"testing"

	"app/modules/linguistics/arabic"
)

// ReadPast reads a last alif after a ya as the alif maqsura it is written tall, as Parse does: حَيَا is of ح ي ي, as
// its present يَحْيَا shows, and not of a waw.
func TestReadPastReadsAlifAfterYaLikeParse(t *testing.T) {
	fromPast, err := ReadPast("حَيَا")
	if err != nil {
		t.Fatal(err)
	}
	fromHeadword, err := Parse("حَيَا - يَحْيَا")
	if err != nil {
		t.Fatal(err)
	}
	wantRoot := [3]rune{arabic.Hah, arabic.Ya, arabic.Ya}
	if fromPast.Root != wantRoot || fromHeadword.Root != wantRoot {
		t.Errorf("ReadPast gives root %q and Parse %q, want %q", fromPast.Root[:], fromHeadword.Root[:], wantRoot[:])
	}
}
