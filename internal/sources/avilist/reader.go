package avilist

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

// record is one row of the main AviList sheet.
type record struct {
	ordinal      int
	rank         string
	order        string
	family       string
	name         string
	authority    string
	biblio       string
	vernacular   string
	changes      string
	proposal     string
	decision     string
	rangeText    string
	extinction   string
	iucn         string
	datazoneURL  string
	bowURL       string
	avibaseID    string
	gender       string
	typeSpecies  string
	typeLocality string
	title        string
	descURL      string
	protonym     string

	// otherVerns are English names from other checklists
	// (for example Clements or BirdLife).
	otherVerns []otherVern
}

// otherVern is an English name taken from a non-AviList column.
type otherVern struct {
	// source is the column header, like "ENGLISH NAME: CLEMENTS v2025".
	source string
	name   string
}

// vernCol is a position of a non-AviList English name column.
type vernCol struct {
	idx    int
	header string
}

// Column headers of the main sheet. Headers that contain a version
// (like "v2026 CHANGES") are found by their suffix instead.
const (
	hOrdinal      = "#"
	hRank         = "RANK"
	hOrder        = "ORDER"
	hFamily       = "FAMILY"
	hName         = "SCIENTIFIC NAME"
	hAuthority    = "AUTHORITY"
	hBiblio       = "BIBLIOGRAPHIC DETAILS"
	hVernacular   = "ENGLISH NAME: AVILIST"
	hVernPrefix   = "ENGLISH NAME:"
	hChanges      = " CHANGES"
	hProposal     = "PROPOSAL NUMBER"
	hDecision     = "DECISION SUMMARY"
	hRange        = "RANGE"
	hExtinction   = "EXTINCTION STATUS"
	hIUCN         = "IUCN RED LIST CATEGORY"
	hDatazoneURL  = "BIRDLIFE DATAZONE URL"
	hBowURL       = "BIRDS OF THE WORLD URL"
	hAvibaseID    = "AVIBASE ID"
	hGender       = "GENDER OF GENUS"
	hTypeSpecies  = "TYPE SPECIES OF GENUS"
	hTypeLocality = "TYPE LOCALITY"
	hTitle        = "TITLE OF ORIGINAL DESCRIPTION"
	hDescURL      = "ORIGINAL DESCRIPTION URL"
	hProtonym     = "PROTONYM"
)

// readRecords reads all rows of the main checklist sheet.
func (a *avilist) readRecords() ([]record, error) {
	f, err := excelize.OpenFile(a.xlsxPath)
	if err != nil {
		return nil, fmt.Errorf("avilist: opening xlsx: %w", err)
	}
	defer f.Close()

	sheet := mainSheet(f.GetSheetList())
	rows, err := f.GetRows(sheet)
	if err != nil {
		return nil, fmt.Errorf("avilist: reading sheet %q: %w", sheet, err)
	}
	if len(rows) < 2 {
		return nil, fmt.Errorf("avilist: sheet %q has no data", sheet)
	}

	col, err := headerIndex(rows[0])
	if err != nil {
		return nil, err
	}
	vernCols := otherVernCols(rows[0])

	res := make([]record, 0, len(rows)-1)
	for _, row := range rows[1:] {
		get := func(header string) string {
			i := col[header]
			if i < 0 || i >= len(row) {
				return ""
			}
			return strings.TrimSpace(row[i])
		}
		if get(hName) == "" {
			continue
		}
		ordinal, _ := strconv.Atoi(get(hOrdinal))
		var verns []otherVern
		for _, vc := range vernCols {
			if vc.idx >= len(row) {
				continue
			}
			name := strings.TrimSpace(row[vc.idx])
			if name != "" {
				verns = append(verns,
					otherVern{source: vc.header, name: name})
			}
		}
		res = append(res, record{
			ordinal:      ordinal,
			rank:         get(hRank),
			order:        get(hOrder),
			family:       get(hFamily),
			name:         get(hName),
			authority:    get(hAuthority),
			biblio:       get(hBiblio),
			vernacular:   get(hVernacular),
			changes:      get(hChanges),
			proposal:     get(hProposal),
			decision:     get(hDecision),
			rangeText:    get(hRange),
			extinction:   get(hExtinction),
			iucn:         get(hIUCN),
			datazoneURL:  get(hDatazoneURL),
			bowURL:       get(hBowURL),
			avibaseID:    get(hAvibaseID),
			gender:       get(hGender),
			typeSpecies:  get(hTypeSpecies),
			typeLocality: get(hTypeLocality),
			title:        get(hTitle),
			descURL:      get(hDescURL),
			protonym:     get(hProtonym),
			otherVerns:   verns,
		})
	}
	return res, nil
}

// mainSheet returns the name of the checklist sheet, which is called
// like "AviList v2026".
func mainSheet(sheets []string) string {
	for _, s := range sheets {
		if strings.HasPrefix(strings.ToLower(s), "avilist") {
			return s
		}
	}
	return sheets[0]
}

// otherVernCols finds English name columns of checklists other than
// AviList, for example "ENGLISH NAME: CLEMENTS v2025".
func otherVernCols(hdr []string) []vernCol {
	var res []vernCol
	for i, v := range hdr {
		v = strings.TrimSpace(v)
		up := strings.ToUpper(v)
		if !strings.HasPrefix(up, hVernPrefix) || up == hVernacular {
			continue
		}
		res = append(res, vernCol{idx: i, header: v})
	}
	return res
}

// headerIndex maps known column headers to their positions and
// returns an error if a required column is missing.
func headerIndex(hdr []string) (map[string]int, error) {
	pos := make(map[string]int, len(hdr))
	for i, v := range hdr {
		v = strings.TrimSpace(v)
		if strings.HasSuffix(v, hChanges) {
			v = hChanges
		}
		pos[v] = i
	}

	required := []string{hOrdinal, hRank, hOrder, hFamily, hName,
		hAuthority, hProtonym}
	for _, h := range required {
		if _, ok := pos[h]; !ok {
			return nil, fmt.Errorf("avilist: column %q not found", h)
		}
	}

	// Optional columns that are absent get -1 and read as empty strings.
	optional := []string{hBiblio, hVernacular, hChanges, hProposal,
		hDecision, hRange, hExtinction, hIUCN, hDatazoneURL, hBowURL,
		hAvibaseID, hGender, hTypeSpecies, hTypeLocality, hTitle,
		hDescURL}
	for _, h := range optional {
		if _, ok := pos[h]; !ok {
			pos[h] = -1
		}
	}
	return pos, nil
}
