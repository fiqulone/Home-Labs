package files

import (
	"slices"
	"testing"
)

func TestNaturalOrderZeroChunk80(t *testing.T) {
	names := []string{"alpha-1004.txt", "beta.txt", "alpha-0000.txt", "alpha-0010.txt", "alpha-0002.txt", "alpha-1003.txt"}
	slices.SortFunc(names, compareNatural80)
	want := []string{"alpha-0000.txt", "alpha-0002.txt", "alpha-0010.txt", "alpha-1003.txt", "alpha-1004.txt", "beta.txt"}
	if !slices.Equal(names, want) {
		t.Fatalf("urutan %v mau %v", names, want)
	}
	if compareNatural80("file2", "file10") >= 0 || compareNatural80("file01", "file1") == 0 {
		t.Fatal("perbandingan natural tidak konsisten")
	}
}
