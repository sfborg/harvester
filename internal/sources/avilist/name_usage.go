package avilist

import (
	"database/sql"
	"fmt"
	"log/slog"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/gnames/gnlib/ent/nomcode"
	"github.com/gnames/gnparser"
	"github.com/gnames/gnuuid"
	"github.com/sfborg/harvester/pkg/data"
	"github.com/sfborg/sflib/pkg/coldp"
)

var parser = gnparser.New(gnparser.NewConfig(
	gnparser.OptCode(nomcode.Zoological),
	gnparser.OptWithDetails(true),
))

// importNameUsages imports accepted taxa, protonym synonyms and
// references. It returns taxon IDs in the same order as records.
func (a *avilist) importNameUsages(recs []record) ([]string, error) {
	ids := make([]string, len(recs))
	nameToID := make(map[string]string, len(recs))
	for i, r := range recs {
		ids[i] = taxonID(r)
		nameToID[r.name] = ids[i]
	}

	refs := make(map[string]coldp.Reference)
	usages := make([]coldp.NameUsage, 0, len(recs))
	acceptedCanonicals := make(map[string]struct{}, len(recs))

	for i, r := range recs {
		refID := addReference(refs, r)
		nu := acceptedUsage(r, ids[i], nameToID[parentName(r)], refID)
		data.AddParsedData(parser, nu)
		acceptedCanonicals[nu.CanonicalSimple] = struct{}{}
		usages = append(usages, *nu)
	}

	// Protonyms are processed after all accepted names are known, so
	// a protonym that is also an accepted name does not become
	// a synonym. A protonym is used only once, by the first taxon in
	// the list. It happens, for example, with nominotypical subspecies,
	// which share the protonym with their species.
	var synCount int
	seen := make(map[string]struct{})
	for i, r := range recs {
		acc := &usages[i]
		syn := protonymUsage(r, acc, acceptedCanonicals)
		if syn != nil {
			key := syn.CanonicalSimple + "|" + syn.Authorship
			if _, ok := seen[key]; ok {
				syn = nil
			} else {
				seen[key] = struct{}{}
			}
		}
		if syn == nil {
			if r.protonym != "" && r.protonym != r.name {
				acc.NameRemarks = joinRemarks(acc.NameRemarks,
					"Protonym: "+r.protonym)
			}
			continue
		}
		acc.BasionymID = syn.ID
		usages = append(usages, *syn)
		synCount++
	}

	refSlice := make([]coldp.Reference, 0, len(refs))
	for _, v := range refs {
		refSlice = append(refSlice, v)
	}
	if err := a.sfga.InsertReferences(refSlice); err != nil {
		return nil, fmt.Errorf("avilist: inserting references: %w", err)
	}
	if err := a.sfga.InsertNameUsages(usages); err != nil {
		return nil, fmt.Errorf("avilist: inserting name usages: %w", err)
	}

	slog.Info("AviList name usages imported",
		"accepted", len(recs), "synonyms", synCount,
		"references", len(refSlice))
	return ids, nil
}

// acceptedUsage creates a name usage for an accepted taxon.
func acceptedUsage(
	r record, id, parentID, refID string,
) *coldp.NameUsage {
	nu := &coldp.NameUsage{
		ID:                   id,
		ParentID:             parentID,
		ScientificName:       r.name,
		Authorship:           r.authority,
		ScientificNameString: strings.TrimSpace(r.name + " " + r.authority),
		Rank:                 coldp.NewRank(r.rank),
		TaxonomicStatus:      coldp.AcceptedTS,
		NameStatus:           coldp.Established,
		Code:                 nomcode.Zoological,
		NameReferenceID:      refID,
		Gender:               coldp.NewGender(r.gender),
		Ordinal:              coldp.ToInt(r.ordinal),
		Extinct:              extinct(r.extinction),
		Link:                 link(r),
		Kingdom:              "Animalia",
		Phylum:               "Chordata",
		Class:                "Aves",
		Order:                r.order,
		Family:               r.family,
		Remarks:              taxonRemarks(r),
	}
	if r.typeSpecies != "" {
		nu.NameRemarks = "Type species: " + r.typeSpecies
	}

	switch r.rank {
	case "genus":
		nu.Genus = r.name
	case "species", "subspecies":
		nu.Genus = strings.Fields(r.name)[0]
	}
	return nu
}

// protonymUsage creates a synonym from the original name of a taxon.
// It returns nil when the protonym is the same name as the accepted
// one, when it is already an accepted name, or when it cannot be
// parsed reliably (protonyms keep their original spelling, for
// example "Casuarius N. Hollandiae").
func protonymUsage(
	r record, acc *coldp.NameUsage, accepted map[string]struct{},
) *coldp.NameUsage {
	if r.protonym == "" || r.protonym == r.name {
		return nil
	}

	name, words := normalizeProtonym(r.protonym)
	auth := strings.TrimSuffix(strings.TrimPrefix(r.authority, "("), ")")
	nu := &coldp.NameUsage{
		ID:                   acc.ID + "-protonym",
		ParentID:             acc.ID,
		ScientificName:       name,
		Authorship:           auth,
		ScientificNameString: strings.TrimSpace(name + " " + auth),
		TaxonomicStatus:      coldp.SynonymTS,
		NameStatus:           coldp.Established,
		Code:                 nomcode.Zoological,
		NameReferenceID:      acc.NameReferenceID,
		OriginalSpelling:     coldp.ToBool(name == r.protonym),
	}
	if name != r.protonym {
		nu.NameRemarks = "Original spelling: " + r.protonym
	}
	data.AddParsedData(parser, nu)

	if !nu.ParseQuality.Valid || nu.ParseQuality.Int64 > 2 {
		return nil
	}
	// Parser might take a part of the name for authorship.
	card := nu.Cardinality.Int64
	if card != int64(words) {
		return nil
	}
	// Protonyms of genera are uninomials, protonyms of species and
	// subspecies are binomials or trinomials. Others, like
	// "Nisus vel accipiter erythronemius", are not usable.
	isGenus := acc.Rank == coldp.NewRank("genus")
	if (isGenus && card != 1) || (!isGenus && (card < 2 || card > 3)) {
		return nil
	}
	if _, ok := accepted[nu.CanonicalSimple]; ok {
		return nil
	}
	nu.Rank = rankByCardinality(nu.Cardinality.Int64)
	return nu
}

// normalizeProtonym converts capitalized epithets to lower case,
// as required by ICZN Art. 28 (for example "Parra Chavaria" becomes
// "Parra chavaria"). Subgenera in parentheses are kept as is.
// It also returns the number of words in the name without subgenus.
func normalizeProtonym(s string) (string, int) {
	parts := strings.Fields(s)
	words := 0
	for i, p := range parts {
		if strings.HasPrefix(p, "(") {
			continue
		}
		words++
		if i == 0 {
			continue
		}
		parts[i] = lowerFirst(p)
	}
	return strings.Join(parts, " "), words
}

func lowerFirst(s string) string {
	r, size := utf8.DecodeRuneInString(s)
	return string(unicode.ToLower(r)) + s[size:]
}

// taxonID returns Avibase ID for species and subspecies. Higher taxa
// do not have Avibase IDs, so their scientific name is used instead.
func taxonID(r record) string {
	if r.avibaseID != "" {
		return r.avibaseID
	}
	return "avilist:" + r.name
}

// parentName finds the name of a parent taxon. Orders have no parent.
func parentName(r record) string {
	words := strings.Fields(r.name)
	switch r.rank {
	case "subspecies":
		return strings.Join(words[:2], " ")
	case "species":
		return words[0]
	case "genus":
		return r.family
	case "family":
		return r.order
	default:
		return ""
	}
}

// addReference saves the original description reference and returns
// its ID, or an empty string if there is no bibliographic data.
func addReference(refs map[string]coldp.Reference, r record) string {
	if r.biblio == "" && r.title == "" {
		return ""
	}
	key := r.biblio + "|" + r.title + "|" + r.descURL
	id := "sf_" + gnuuid.New(key).String()
	if _, ok := refs[id]; !ok {
		refs[id] = coldp.Reference{
			ID:       id,
			Citation: r.biblio,
			Title:    r.title,
			Link:     r.descURL,
		}
	}
	return id
}

// extinct is true only for taxa that are definitely extinct. Possibly
// extinct taxa and taxa extinct in the wild are left undefined, their
// status is kept in remarks.
func extinct(status string) sql.NullBool {
	switch strings.ToLower(status) {
	case "extinct", "(extinct)":
		return coldp.ToBool(true)
	default:
		return sql.NullBool{}
	}
}

// link prefers Birds of the World page, then BirdLife DataZone page.
func link(r record) string {
	if r.bowURL != "" {
		return r.bowURL
	}
	return r.datazoneURL
}

func taxonRemarks(r record) string {
	var res string
	if r.extinction != "" {
		res = joinRemarks(res, "Extinction status: "+r.extinction)
	}
	if r.changes != "" {
		res = joinRemarks(res, "Changes: "+r.changes)
	}
	if r.proposal != "" {
		res = joinRemarks(res, "Proposal: "+r.proposal)
	}
	if r.decision != "" {
		res = joinRemarks(res, "Decision summary: "+r.decision)
	}
	return res
}

func joinRemarks(a, b string) string {
	if a == "" {
		return b
	}
	return a + "; " + b
}

func rankByCardinality(c int64) coldp.Rank {
	switch c {
	case 1:
		return coldp.NewRank("genus")
	case 2:
		return coldp.NewRank("species")
	case 3:
		return coldp.NewRank("subspecies")
	default:
		return coldp.NewRank("")
	}
}
