package avilist

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNormalizeProtonym(t *testing.T) {
	assert := assert.New(t)
	tests := []struct {
		msg, in, out string
		words        int
	}{
		{"species", "Parra Chavaria", "Parra chavaria", 2},
		{"lower case", "Tinamus tataupa", "Tinamus tataupa", 2},
		{"subgenus", "Psittacus (Conurus) Himalayanus",
			"Psittacus (Conurus) himalayanus", 2},
		{"genus", "Ortalida", "Ortalida", 1},
		{"diacritics", "Struthio Ëmu", "Struthio ëmu", 2},
	}
	for _, v := range tests {
		res, words := normalizeProtonym(v.in)
		assert.Equal(v.out, res, v.msg)
		assert.Equal(v.words, words, v.msg)
	}
}

func TestParentName(t *testing.T) {
	assert := assert.New(t)
	tests := []struct {
		msg string
		r   record
		out string
	}{
		{"subspecies", record{rank: "subspecies",
			name: "Struthio camelus syriacus"}, "Struthio camelus"},
		{"species", record{rank: "species",
			name: "Struthio camelus"}, "Struthio"},
		{"genus", record{rank: "genus", name: "Struthio",
			family: "Struthionidae"}, "Struthionidae"},
		{"family", record{rank: "family", name: "Struthionidae",
			order: "Struthioniformes"}, "Struthioniformes"},
		{"order", record{rank: "order", name: "Struthioniformes"}, ""},
	}
	for _, v := range tests {
		assert.Equal(v.out, parentName(v.r), v.msg)
	}
}

func TestExtinct(t *testing.T) {
	assert := assert.New(t)
	assert.True(extinct("Extinct").Bool)
	assert.True(extinct("(extinct)").Valid)
	assert.False(extinct("(possibly extinct)").Valid)
	assert.False(extinct("Extinct in the Wild").Valid)
	assert.False(extinct("").Valid)
}

func TestHeaderIndex(t *testing.T) {
	assert := assert.New(t)
	hdr := []string{"#", "RANK", "ORDER", "FAMILY", "SCIENTIFIC NAME",
		"AUTHORITY", "v2027 CHANGES", "PROTONYM"}
	pos, err := headerIndex(hdr)
	assert.Nil(err)
	assert.Equal(6, pos[hChanges])
	assert.Equal(-1, pos[hRange])

	_, err = headerIndex(hdr[1:])
	assert.NotNil(err)
}

func TestOtherVernCols(t *testing.T) {
	assert := assert.New(t)
	hdr := []string{"#", "ENGLISH NAME: AVILIST", "RANGE",
		"English name: Clements v2025", " ENGLISH NAME: BIRDLIFE v9 "}
	res := otherVernCols(hdr)
	assert.Equal([]vernCol{
		{idx: 3, header: "English name: Clements v2025"},
		{idx: 4, header: "ENGLISH NAME: BIRDLIFE v9"},
	}, res)
}

func TestOtherVernaculars(t *testing.T) {
	assert := assert.New(t)
	r := record{
		vernacular: "Common Ostrich",
		otherVerns: []otherVern{
			{source: "ENGLISH NAME: CLEMENTS", name: "common ostrich"},
			{source: "ENGLISH NAME: BIRDLIFE", name: "Ostrich"},
			{source: "ENGLISH NAME: OTHER", name: "Ostrich"},
		},
	}
	res := otherVernaculars("1", r)
	assert.Len(res, 1)
	assert.Equal("Ostrich", res[0].Name)
	assert.Equal("ENGLISH NAME: BIRDLIFE", res[0].Remarks)
	assert.False(res[0].Preferred.Valid)
}
