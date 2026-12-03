package avilist

import (
	"fmt"
	"log/slog"
	"strings"

	"github.com/sfborg/sflib/pkg/coldp"
)

// importTaxonData imports vernacular names, ranges, type localities
// and IUCN Red List categories. The ids slice has taxon IDs in the
// same order as records.
func (a *avilist) importTaxonData(recs []record, ids []string) error {
	var (
		verns []coldp.Vernacular
		dists []coldp.Distribution
		types []coldp.TypeMaterial
		props []coldp.TaxonProperty
	)

	for i, r := range recs {
		id := ids[i]
		if r.vernacular != "" {
			verns = append(verns, coldp.Vernacular{
				TaxonID:   id,
				Name:      r.vernacular,
				Language:  "eng",
				Preferred: coldp.ToBool(true),
			})
		}
		verns = append(verns, otherVernaculars(id, r)...)
		if r.rangeText != "" {
			dists = append(dists, coldp.Distribution{
				TaxonID:   id,
				Area:      r.rangeText,
				Gazetteer: coldp.TextGz,
			})
		}
		if r.typeLocality != "" {
			types = append(types, coldp.TypeMaterial{
				ID:       id + "-type",
				NameID:   id,
				Locality: r.typeLocality,
			})
		}
		if r.iucn != "" {
			props = append(props, coldp.TaxonProperty{
				TaxonID:  id,
				Property: "IUCN Red List category",
				Value:    r.iucn,
			})
		}
	}

	if err := a.sfga.InsertVernaculars(verns); err != nil {
		return fmt.Errorf("avilist: inserting vernaculars: %w", err)
	}
	if err := a.sfga.InsertDistributions(dists); err != nil {
		return fmt.Errorf("avilist: inserting distributions: %w", err)
	}
	if err := a.sfga.InsertTypeMaterials(types); err != nil {
		return fmt.Errorf("avilist: inserting type materials: %w", err)
	}
	if err := a.sfga.InsertTaxonProperties(props); err != nil {
		return fmt.Errorf("avilist: inserting taxon properties: %w", err)
	}

	slog.Info("AviList taxon data imported",
		"vernaculars", len(verns), "distributions", len(dists),
		"type_materials", len(types), "iucn", len(props))
	return nil
}

// otherVernaculars returns English names from other checklists that
// differ from the AviList name. They are not marked as preferred, and
// their source column is kept in remarks. Duplicates are skipped.
func otherVernaculars(id string, r record) []coldp.Vernacular {
	var res []coldp.Vernacular
	seen := map[string]struct{}{strings.ToLower(r.vernacular): {}}
	for _, v := range r.otherVerns {
		key := strings.ToLower(v.name)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		res = append(res, coldp.Vernacular{
			TaxonID:  id,
			Name:     v.name,
			Language: "eng",
			Remarks:  v.source,
		})
	}
	return res
}
