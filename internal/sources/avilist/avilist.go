// Package avilist converts AviList: The Global Avian Checklist to SFGA.
package avilist

import (
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"

	"github.com/gnames/gn"
	"github.com/gnames/gnsys"
	"github.com/sfborg/harvester/internal/base"
	"github.com/sfborg/harvester/pkg/config"
	"github.com/sfborg/harvester/pkg/data"
	"github.com/sfborg/sflib/pkg/sfga"
)

type avilist struct {
	data.Convertor
	cfg      config.Config
	sfga     sfga.Archive
	xlsxPath string
}

// New creates a convertor for the AviList checklist.
func New(cfg config.Config) data.Convertor {
	set := data.DataSet{
		Label: "avilist",
		Name:  "AviList: The Global Avian Checklist",
		Notes: `AviList website refuses automated downloads, so the
extended version of the checklist (xlsx) has to be downloaded
manually from https://www.avilist.org/checklist/ and given to
harvester with the -f flag.

Example:
  harvester get avilist -d 2026-10-20 \
    -f ~/Downloads/AviList-v2026-20Oct2026-extended-version.xlsx`,
		ManualSteps: true,
		URL: "https://www.avilist.org/wp-content/uploads/2026/10/" +
			"AviList-v2026-20Oct2026-extended-version.xlsx",
	}
	res := avilist{
		cfg:       cfg,
		Convertor: base.New(cfg, &set),
	}
	return &res
}

// Download requires a local copy of the checklist, because AviList
// website rejects automated clients.
func (a *avilist) Download() (string, error) {
	if a.cfg.LoadFile == "" {
		return "", errors.New(
			"avilist: download the extended xlsx file from " +
				"https://www.avilist.org/checklist/ and provide it " +
				"with the -f flag",
		)
	}
	return a.Convertor.Download()
}

// Extract copies the xlsx file to the extract directory. When the
// download step was skipped, it reuses the previously copied file.
func (a *avilist) Extract(path string) error {
	if path == "" {
		slog.Info("skip extraction (using cached files)")
		return a.findXlsx()
	}

	if !strings.HasSuffix(strings.ToLower(path), ".xlsx") {
		return fmt.Errorf("avilist: expected an xlsx file, got %s", path)
	}

	slog.Info("copying AviList xlsx file")
	gn.Info("Copying AviList xlsx file")
	a.xlsxPath = filepath.Join(a.cfg.ExtractDir, filepath.Base(path))
	_, err := gnsys.CopyFile(path, a.xlsxPath)
	return err
}

func (a *avilist) findXlsx() error {
	pattern := filepath.Join(a.cfg.ExtractDir, "*.xlsx")
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return err
	}
	if len(matches) == 0 {
		return fmt.Errorf("avilist: no xlsx file found in %s",
			a.cfg.ExtractDir)
	}
	a.xlsxPath = matches[0]
	return nil
}

// InitSfga creates the SFGA archive and keeps a reference to it.
func (a *avilist) InitSfga() (sfga.Archive, error) {
	arc, err := a.Convertor.InitSfga()
	if err != nil {
		return nil, err
	}
	a.sfga = arc
	return arc, nil
}
