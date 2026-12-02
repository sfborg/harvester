package list

import (
	"github.com/sfborg/harvester/internal/sources/arctos"
	"github.com/sfborg/harvester/internal/sources/avilist"
	"github.com/sfborg/harvester/internal/sources/brasilefauna"
	"github.com/sfborg/harvester/internal/sources/brasilflora"
	"github.com/sfborg/harvester/internal/sources/mdd"
	"github.com/sfborg/harvester/internal/sources/clbsrc"
	"github.com/sfborg/harvester/internal/sources/grin"
	"github.com/sfborg/harvester/internal/sources/ioc"
	"github.com/sfborg/harvester/internal/sources/ion"
	"github.com/sfborg/harvester/internal/sources/ipni"
	"github.com/sfborg/harvester/internal/sources/itis"
	"github.com/sfborg/harvester/internal/sources/iucn"
	"github.com/sfborg/harvester/internal/sources/lpsn"
	"github.com/sfborg/harvester/internal/sources/mycobank"
	"github.com/sfborg/harvester/internal/sources/ncbi"
	"github.com/sfborg/harvester/internal/sources/nzor"
	"github.com/sfborg/harvester/internal/sources/ott"
	"github.com/sfborg/harvester/internal/sources/paleodb"
	"github.com/sfborg/harvester/internal/sources/scarabs"
	"github.com/sfborg/harvester/internal/sources/wcvp"
	"github.com/sfborg/harvester/internal/sources/wikisp"
	"github.com/sfborg/harvester/internal/sources/worldplants"
	"github.com/sfborg/harvester/internal/sources/worms"
	"github.com/sfborg/harvester/internal/sources/wsc"
	"github.com/sfborg/harvester/pkg/config"
	"github.com/sfborg/harvester/pkg/data"
)

func GetDataSets(cfg config.Config) map[string]data.Convertor {
	// The keys of the map are the names of the data sources, and the
	//  values are the corresponding data converters.
	ds := []data.Convertor{
		arctos.New(cfg),
		avilist.New(cfg),
		mdd.New(cfg),
		ipni.New(cfg),
		grin.New(cfg),
		mycobank.New(cfg),
		ion.New(cfg),
		ioc.New(cfg),
		itis.New(cfg),
		lpsn.New(cfg),
		ncbi.New(cfg),
		nzor.New(cfg),
		ott.New(cfg),
		paleodb.New(cfg),
		wcvp.New(cfg),
		worldplants.New(cfg),
		wikisp.New(cfg),
		worms.New(cfg),

		// ChecklistBank sources.
		clbsrc.NewGeneric(cfg),
		brasilefauna.New(cfg),
		brasilflora.New(cfg),
		iucn.New(cfg),
		scarabs.New(cfg),
		wsc.New(cfg),
	}

	res := make(map[string]data.Convertor)

	for i := range ds {
		res[ds[i].Label()] = ds[i]
	}
	return res
}
