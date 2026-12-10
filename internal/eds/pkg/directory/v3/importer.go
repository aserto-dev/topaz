package v3

import (
	"context"
	"errors"
	"fmt"
	"io"

	dsc "github.com/aserto-dev/topaz/api/directory/v3/common"
	dsi "github.com/aserto-dev/topaz/api/directory/v3/importer"
	"github.com/aserto-dev/topaz/internal/eds/pkg/bdb"
	"github.com/aserto-dev/topaz/internal/eds/pkg/ds"
	"github.com/aserto-dev/topaz/pkg/directory/derr"
	"github.com/aserto-dev/topaz/pkg/directory/validator"
	aerr "github.com/aserto-dev/topaz/pkg/errors"

	"github.com/rs/zerolog"
	bolt "go.etcd.io/bbolt"
	"google.golang.org/grpc/status"
)

type Importer struct {
	logger *zerolog.Logger
	store  *bdb.BoltDB
}

var _ dsi.ImporterServer = (*Importer)(nil)

const (
	dsiObjects   string = "objects"
	dsiRelations string = "relations"
)

type dsiCounters map[string]*dsi.ImportCounter

func NewImporter(logger *zerolog.Logger, store *bdb.BoltDB) *Importer {
	return &Importer{
		logger: logger,
		store:  store,
	}
}

func (s *Importer) Import(stream dsi.Importer_ImportServer) error {
	ctx := stream.Context()

	ctr := dsiCounters{
		dsiObjects:   &dsi.ImportCounter{Recv: 0, Set: 0, Delete: 0, Error: 0, Type: dsiObjects},
		dsiRelations: &dsi.ImportCounter{Recv: 0, Set: 0, Delete: 0, Error: 0, Type: dsiRelations},
	}

	importErr := s.store.DB().Batch(func(tx *bolt.Tx) error {
		for {
			select {
			case <-ctx.Done(): // exit if context is done
				return ctx.Err()
			default:
			}

			req, err := stream.Recv()
			if errors.Is(err, io.EOF) {
				s.logger.Trace().Msg("import stream EOF")
				return s.sendCounters(ctr, stream)
			}

			if err != nil {
				s.logger.Trace().Str("err", err.Error()).Msg("cannot receive req")
				continue
			}

			if err := s.handleImportRequest(ctx, tx, req, ctr); err != nil {
				if stat, ok := status.FromError(err); ok {
					status := &dsi.ImportStatus{
						Code: uint32(stat.Code()),
						Msg:  stat.Message(),
						Req:  req,
					}

					if err := stream.Send(&dsi.ImportResponse{Msg: &dsi.ImportResponse_Status{Status: status}}); err != nil {
						s.logger.Err(err).Msg("failed to send import status")
					}
				}
			}
		}
	})

	return importErr
}

func (s *Importer) handleImportRequest(ctx context.Context, tx *bolt.Tx, req *dsi.ImportRequest, ctr dsiCounters) error {
	switch m := req.GetMsg().(type) {
	case *dsi.ImportRequest_Object:
		if req.GetOpCode() == dsi.Opcode_OPCODE_SET {
			if err := s.objectSetHandler(ctx, tx, m.Object); true {
				ctr[dsiObjects] = s.updateCounter(ctr[dsiObjects], req.GetOpCode(), err)
				return err
			}
		}

		if req.GetOpCode() == dsi.Opcode_OPCODE_DELETE {
			if err := s.objectDeleteHandler(ctx, tx, m.Object); true {
				ctr[dsiObjects] = s.updateCounter(ctr[dsiObjects], req.GetOpCode(), err)
				return err
			}
		}

		if req.GetOpCode() == dsi.Opcode_OPCODE_DELETE_WITH_RELATIONS {
			if err := s.objectDeleteWithRelationsHandler(ctx, tx, m.Object); true {
				ctr[dsiObjects] = s.updateCounter(ctr[dsiObjects], req.GetOpCode(), err)
				return err
			}
		}

		return derr.ErrUnknownOpCode.Msgf("%s - %d", req.GetOpCode().String(), int32(req.GetOpCode()))

	case *dsi.ImportRequest_Relation:
		if req.GetOpCode() == dsi.Opcode_OPCODE_SET {
			if err := s.relationSetHandler(ctx, tx, m.Relation); true {
				ctr[dsiRelations] = s.updateCounter(ctr[dsiRelations], req.GetOpCode(), err)
				return err
			}
		}

		if req.GetOpCode() == dsi.Opcode_OPCODE_DELETE {
			if err := s.relationDeleteHandler(ctx, tx, m.Relation); true {
				ctr[dsiRelations] = s.updateCounter(ctr[dsiRelations], req.GetOpCode(), err)
				return err
			}
		}

		if req.GetOpCode() == dsi.Opcode_OPCODE_DELETE_WITH_RELATIONS {
			return derr.ErrInvalidOpCode.Msgf("%s for type relation", req.GetOpCode().String())
		}

		return derr.ErrUnknownOpCode.Msgf("%s - %d", req.GetOpCode().String(), int32(req.GetOpCode()))

	default:
		return derr.ErrUnknown.Msgf("import request")
	}
}

func (s *Importer) objectSetHandler(ctx context.Context, tx *bolt.Tx, req *dsc.Object) error {
	s.logger.Debug().Interface("object", req).Msg("ImportObject")

	if req == nil {
		return derr.ErrInvalidObject.Msg("nil")
	}

	if err := validator.Object(req); err != nil {
		return err
	}

	obj := ds.Object(req)
	if err := obj.Validate(s.store.MC()); err != nil {
		return s.modelValidateError(err)
	}

	etag := obj.Hash()

	updReq, err := ds.UpdateMetadataObject(ctx, tx, bdb.ObjectsPath, obj.Key(), req)
	if err != nil {
		return err
	}

	if etag == updReq.GetEtag() {
		s.logger.Trace().Bytes("key", obj.Key()).Str("etag-equal", etag).Msg("ImportObject")
		return nil
	}

	updReq.Etag = etag

	if _, err := bdb.Set(ctx, tx, bdb.ObjectsPath, ds.Object(updReq).Key(), updReq); err != nil {
		return derr.ErrInvalidObject.Msg("set")
	}

	return nil
}

func (s *Importer) objectDeleteHandler(ctx context.Context, tx *bolt.Tx, req *dsc.Object) error {
	s.logger.Debug().Interface("object", req).Msg("ImportObject")

	if req == nil {
		return derr.ErrInvalidObject.Msg("nil")
	}

	if err := validator.Object(req); err != nil {
		return err
	}

	obj := ds.Object(req)
	if err := obj.Validate(s.store.MC()); err != nil {
		return s.modelValidateError(err)
	}

	if err := bdb.Delete(ctx, tx, bdb.ObjectsPath, obj.Key()); err != nil {
		return derr.ErrInvalidObject.Msg("delete")
	}

	return nil
}

func (s *Importer) objectDeleteWithRelationsHandler(ctx context.Context, tx *bolt.Tx, req *dsc.Object) error {
	s.logger.Debug().Interface("object", req).Msg("ImportObject")

	if req == nil {
		return derr.ErrInvalidObject.Msg("nil")
	}

	if err := validator.Object(req); err != nil {
		return err
	}

	obj := ds.Object(req)
	if err := obj.Validate(s.store.MC()); err != nil {
		return s.modelValidateError(err)
	}

	if err := bdb.Delete(ctx, tx, bdb.ObjectsPath, obj.Key()); err != nil {
		return derr.ErrInvalidObject.Msg("delete")
	}

	// incoming object relations of object instance (result.type == incoming.subject.type && result.key == incoming.subject.key)
	if err := s.deleteObjectRelations(ctx, tx, bdb.RelationsSubPath, req); err != nil {
		return err
	}

	// outgoing object relations of object instance (result.type == outgoing.object.type && result.key == outgoing.object.key)
	if err := s.deleteObjectRelations(ctx, tx, bdb.RelationsObjPath, req); err != nil {
		return err
	}

	return nil
}

func (*Importer) deleteObjectRelations(ctx context.Context, tx *bolt.Tx, path bdb.Path, obj *dsc.Object) error {
	iter, err := bdb.NewScanIterator[dsc.Relation](
		ctx, tx, path,
		bdb.WithKeyFilter(append(ds.Object(obj).Key(), ds.InstanceSeparator)),
	)
	if err != nil {
		return err
	}

	for iter.Next() {
		rel := ds.Relation(iter.Value())
		if err := bdb.Delete(ctx, tx, bdb.RelationsObjPath, rel.ObjKey()); err != nil {
			return err
		}

		if err := bdb.Delete(ctx, tx, bdb.RelationsSubPath, rel.SubKey()); err != nil {
			return err
		}
	}

	return nil
}

func (s *Importer) relationSetHandler(ctx context.Context, tx *bolt.Tx, req *dsc.Relation) error {
	s.logger.Debug().Interface("relation", req).Msg("ImportRelation")

	if req == nil {
		return derr.ErrInvalidRelation.Msg("nil")
	}

	if err := validator.Relation(req); err != nil {
		return err
	}

	rel := ds.Relation(req)
	if err := rel.Validate(s.store.MC()); err != nil {
		return s.modelValidateError(err)
	}

	etag := rel.Hash()

	updReq, err := ds.UpdateMetadataRelation(ctx, tx, bdb.RelationsObjPath, rel.ObjKey(), req)
	if err != nil {
		return err
	}

	if etag == updReq.GetEtag() {
		s.logger.Trace().Bytes("key", rel.ObjKey()).Str("etag-equal", etag).Msg("ImportRelation")
		return nil
	}

	updReq.Etag = etag

	if _, err := bdb.Set(ctx, tx, bdb.RelationsObjPath, ds.Relation(updReq).ObjKey(), updReq); err != nil {
		return derr.ErrInvalidRelation.Msg("set")
	}

	if _, err := bdb.Set(ctx, tx, bdb.RelationsSubPath, ds.Relation(updReq).SubKey(), updReq); err != nil {
		return derr.ErrInvalidRelation.Msg("set")
	}

	return nil
}

func (s *Importer) relationDeleteHandler(ctx context.Context, tx *bolt.Tx, req *dsc.Relation) error {
	s.logger.Debug().Interface("relation", req).Msg("ImportRelation")

	if req == nil {
		return derr.ErrInvalidRelation.Msg("nil")
	}

	if err := validator.Relation(req); err != nil {
		return err
	}

	rel := ds.Relation(req)
	if err := rel.Validate(s.store.MC()); err != nil {
		return s.modelValidateError(err)
	}

	if err := bdb.Delete(ctx, tx, bdb.RelationsObjPath, rel.ObjKey()); err != nil {
		return derr.ErrInvalidRelation.Msg("delete")
	}

	if err := bdb.Delete(ctx, tx, bdb.RelationsSubPath, rel.SubKey()); err != nil {
		return derr.ErrInvalidRelation.Msg("delete")
	}

	return nil
}

func (s *Importer) sendCounters(ctr dsiCounters, stream dsi.Importer_ImportServer) error {
	for _, c := range ctr {
		if err := stream.Send(&dsi.ImportResponse{Msg: &dsi.ImportResponse_Counter{Counter: c}}); err != nil {
			s.logger.Error().Err(err).Msgf("sending %q counter to client", c.GetType())
			return err
		}
	}

	return nil
}

func (s *Importer) updateCounter(c *dsi.ImportCounter, opCode dsi.Opcode, err error) *dsi.ImportCounter {
	c.Recv++

	switch {
	case err != nil:
		c.Error++
	case opCode == dsi.Opcode_OPCODE_SET:
		c.Set++
	case opCode == dsi.Opcode_OPCODE_DELETE:
		c.Delete++
	case opCode == dsi.Opcode_OPCODE_DELETE_WITH_RELATIONS:
		c.Delete++
	}

	return c
}

func (s *Importer) modelValidateError(e error) error {
	var x *aerr.AsertoError
	if ok := errors.As(e, &x); ok {
		dataMsg, ok := x.Fields()[aerr.MessageKey].(string)
		if ok {
			if x.Message != "" {
				x.Message = fmt.Sprintf("%q: %s", dataMsg, x.Message)
			} else {
				x.Message = dataMsg
			}
		}
	}

	return e
}
