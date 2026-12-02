package avilist

import (
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/sfborg/sflib/pkg/coldp"
	"github.com/xuri/excelize/v2"
)

// File names look like "AviList-v2026-20Oct2026-extended-version.xlsx".
var (
	versionRe = regexp.MustCompile(`(?i)-v(\d{4}[a-z]?)-`)
	dateRe    = regexp.MustCompile(`-(\d{1,2}[A-Z][a-z]{2}\d{4})-`)
	doiRe     = regexp.MustCompile(`10\.\d{4,}/\S+`)
)

func (a *avilist) importMeta() error {
	meta := coldp.Meta{
		Title: "AviList: The Global Avian Checklist",
		Description: "AviList is a unified global checklist of the " +
			"world's birds. It harmonizes the IOC World Bird List, " +
			"eBird/Clements Checklist and HBW/BirdLife Taxonomic " +
			"Checklist into a single taxonomy.",
		URL:             "https://www.avilist.org",
		License:         "CC BY 4.0",
		TaxonomicScope:  "Aves",
		GeographicScope: "global",
	}

	file := filepath.Base(a.xlsxPath)
	if m := versionRe.FindStringSubmatch(file); m != nil {
		meta.Version = m[1]
		meta.DOI = "10.2173/avilist.v" + m[1]
	}
	if m := dateRe.FindStringSubmatch(file); m != nil {
		if t, err := time.Parse("2Jan2006", m[1]); err == nil {
			meta.Issued = t.Format("2006-01-02")
		}
	}

	if citation := a.citation(); citation != "" {
		meta.Citation = citation
		if doi := doiRe.FindString(citation); doi != "" {
			meta.DOI = doi
		}
	}

	// Issued and Version from -d and -v flags are applied by harvester
	// for all sources.
	return a.sfga.InsertMeta(&meta)
}

// citation returns the recommended citation from the
// "Recommended citation" sheet, or an empty string.
func (a *avilist) citation() string {
	f, err := excelize.OpenFile(a.xlsxPath)
	if err != nil {
		return ""
	}
	defer f.Close()

	for _, s := range f.GetSheetList() {
		if !strings.Contains(strings.ToLower(s), "citation") {
			continue
		}
		rows, err := f.GetRows(s)
		if err != nil || len(rows) == 0 || len(rows[0]) == 0 {
			return ""
		}
		return strings.TrimSpace(rows[0][0])
	}
	return ""
}
