package avilist

import (
	"log/slog"

	"github.com/gnames/gn"
	"github.com/sfborg/sflib/pkg/sfga"
)

// ToSfga converts the AviList checklist to SFGA format.
func (a *avilist) ToSfga(arc sfga.Archive) error {
	a.sfga = arc

	slog.Info("importing AviList meta")
	gn.Info("Importing AviList meta")
	if err := a.importMeta(); err != nil {
		return err
	}

	slog.Info("reading AviList checklist")
	gn.Info("Reading AviList checklist")
	recs, err := a.readRecords()
	if err != nil {
		return err
	}

	slog.Info("importing AviList names")
	gn.Info("Importing AviList names")
	ids, err := a.importNameUsages(recs)
	if err != nil {
		return err
	}

	slog.Info("importing AviList vernaculars, ranges and types")
	gn.Info("Importing AviList vernaculars, ranges and types")
	return a.importTaxonData(recs, ids)
}
