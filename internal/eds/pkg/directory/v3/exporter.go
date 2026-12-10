package v3

import (
	"encoding/json"

	dsc "github.com/aserto-dev/topaz/api/directory/v3/common"
	dse "github.com/aserto-dev/topaz/api/directory/v3/exporter"
	"github.com/aserto-dev/topaz/internal/eds/pkg/bdb"
	"github.com/aserto-dev/topaz/internal/eds/pkg/ds"
	"github.com/aserto-dev/topaz/pkg/directory/pb"

	"github.com/rs/zerolog"
	bolt "go.etcd.io/bbolt"
)

type Exporter struct {
	logger *zerolog.Logger
	store  *bdb.BoltDB
}

var _ dse.ExporterServer = (*Exporter)(nil)

func NewExporter(logger *zerolog.Logger, store *bdb.BoltDB) *Exporter {
	return &Exporter{
		logger: logger,
		store:  store,
	}
}

func (s *Exporter) Export(req *dse.ExportRequest, stream dse.Exporter_ExportServer) error {
	logger := s.logger.With().Str("method", "Export").Interface("req", req).Logger()

	err := s.store.DB().View(func(tx *bolt.Tx) error {
		// stats mode, short circuits when enabled
		if req.GetOptions()&uint32(dse.Option_OPTION_STATS) != 0 {
			if err := s.exportStats(tx, stream, req.GetOptions()); err != nil {
				logger.Error().Err(err).Msg("export_stats")
				return err
			}

			return nil
		}

		if req.GetOptions()&uint32(dse.Option_OPTION_DATA_OBJECTS) != 0 {
			if err := s.exportObjects(tx, stream); err != nil {
				logger.Error().Err(err).Msg("export_objects")
				return err
			}
		}

		if req.GetOptions()&uint32(dse.Option_OPTION_DATA_RELATIONS) != 0 {
			if err := s.exportRelations(tx, stream); err != nil {
				logger.Error().Err(err).Msg("export_relations")
				return err
			}
		}

		return nil
	})

	return err
}

func (s *Exporter) exportObjects(tx *bolt.Tx, stream dse.Exporter_ExportServer) error {
	iter, err := bdb.NewScanIterator[dsc.Object](stream.Context(), tx, bdb.ObjectsPath)
	if err != nil {
		return err
	}

	for iter.Next() {
		obj := ds.PatchObjectRead(iter.Value())
		if err := stream.Send(&dse.ExportResponse{Msg: &dse.ExportResponse_Object{Object: obj}}); err != nil {
			return err
		}
	}

	return nil
}

func (s *Exporter) exportRelations(tx *bolt.Tx, stream dse.Exporter_ExportServer) error {
	iter, err := bdb.NewScanIterator[dsc.Relation](stream.Context(), tx, bdb.RelationsObjPath)
	if err != nil {
		return err
	}

	for iter.Next() {
		if err := stream.Send(&dse.ExportResponse{Msg: &dse.ExportResponse_Relation{Relation: iter.Value()}}); err != nil {
			return err
		}
	}

	return nil
}

func (s *Exporter) exportStats(tx *bolt.Tx, stream dse.Exporter_ExportServer, opts uint32) error {
	stats := ds.NewStats()

	// object stats.
	if opts&uint32(dse.Option_OPTION_DATA_OBJECTS) != 0 {
		if err := stats.CountObjects(stream.Context(), tx); err != nil {
			return err
		}
	}

	// relation stats.
	if opts&uint32(dse.Option_OPTION_DATA_RELATIONS) != 0 {
		if err := stats.CountRelations(stream.Context(), tx); err != nil {
			return err
		}
	}

	buf, err := json.Marshal(stats.Stats)
	if err != nil {
		return err
	}

	resp := pb.NewStruct()
	if err := resp.UnmarshalJSON(buf); err != nil {
		return err
	}

	if err := stream.Send(&dse.ExportResponse{Msg: &dse.ExportResponse_Stats{Stats: resp}}); err != nil {
		return err
	}

	return nil
}
