package harvester

import (
	"testing"
	"time"

	"github.com/sfborg/harvester/pkg/config"
	"github.com/sfborg/sflib/pkg/coldp"
	"github.com/sfborg/sflib/pkg/sfga"
	"github.com/stretchr/testify/assert"
)

// metaArchive records metadata given to InsertMeta.
type metaArchive struct {
	sfga.Archive
	meta *coldp.Meta
}

func (m *metaArchive) InsertMeta(meta *coldp.Meta) error {
	m.meta = meta
	return nil
}

func TestMetaOverrideIssued(t *testing.T) {
	assert := assert.New(t)
	today := time.Now().Format("2006-01-02")
	tests := []struct {
		msg, flag, source, out string
	}{
		{"flag wins", "2027-01-01", "2026-10-20", "2027-01-01"},
		{"source date kept", "", "2026-10-20", "2026-10-20"},
		{"today as fallback", "", "", today},
	}
	for _, v := range tests {
		arc := &metaArchive{}
		cfg := config.New(config.OptArchiveDate(v.flag))
		m := metaOverrideArchive{Archive: arc, cfg: cfg}
		err := m.InsertMeta(&coldp.Meta{Issued: v.source})
		assert.Nil(err, v.msg)
		assert.Equal(v.out, arc.meta.Issued, v.msg)
	}
}
