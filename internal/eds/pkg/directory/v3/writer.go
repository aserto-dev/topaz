package v3

import (
	"bytes"
	"context"

	dsc "github.com/aserto-dev/topaz/api/directory/v3/common"
	dsw "github.com/aserto-dev/topaz/api/directory/v3/writer"
	"github.com/aserto-dev/topaz/internal/azm/model"
	"github.com/aserto-dev/topaz/internal/azm/safe"
	v3 "github.com/aserto-dev/topaz/internal/azm/v3"
	"github.com/aserto-dev/topaz/internal/eds/pkg/bdb"
	"github.com/aserto-dev/topaz/internal/eds/pkg/ds"
	"github.com/aserto-dev/topaz/internal/headers"
	"github.com/aserto-dev/topaz/pkg/directory/derr"
	"github.com/aserto-dev/topaz/pkg/directory/validator"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/grpc-ecosystem/go-grpc-middleware/v2/metadata"

	"github.com/rs/zerolog"
	bolt "go.etcd.io/bbolt"
)

type Writer struct {
	logger *zerolog.Logger
	store  *bdb.BoltDB
}

var _ dsw.WriterServer = (*Writer)(nil)

func NewWriter(logger *zerolog.Logger, store *bdb.BoltDB) *Writer {
	return &Writer{
		logger: logger,
		store:  store,
	}
}

// SetManifest.
func (s *Writer) SetManifest(ctx context.Context, req *dsw.SetManifestRequest) (*dsw.SetManifestResponse, error) {
	resp := &dsw.SetManifestResponse{Manifest: &dsc.Manifest{}, Metadata: &dsc.Metadata{}}

	man := safe.Manifest(&dsc.Manifest{Data: req.GetData()})

	md := &dsc.Metadata{
		UpdatedAt: timestamppb.Now(),
		Etag:      man.Hash(),
	}

	mod, err := v3.Load(bytes.NewReader(req.GetData()))
	if err != nil {
		return resp, err
	}

	if err := mod.Validate(); err != nil {
		return resp, err
	}

	mod.Metadata = &model.Metadata{
		UpdatedAt: md.GetUpdatedAt().AsTime(),
		ETag:      md.GetEtag(),
	}

	inv := mod.Invert()

	dbErr := s.store.DB().Update(func(tx *bolt.Tx) error {
		// write manifest file byte stream.
		if err := bdb.SetKey(tx, bdb.ManifestPath, bdb.ManifestKey, man.GetData()); err != nil {
			return err
		}

		// write the model
		if _, err := bdb.SetAny(ctx, tx, bdb.ManifestPath, bdb.ModelKey, mod); err != nil {
			return err
		}

		// write the inverted model.
		if _, err := bdb.SetAny(ctx, tx, bdb.ManifestPath, bdb.ModelKey, inv); err != nil {
			return err
		}

		// write the metadata instance.
		if _, err := bdb.Set(ctx, tx, bdb.ManifestPathV3, bdb.MetadataKey, md); err != nil {
			return err
		}

		return nil
	})
	if dbErr != nil {
		return resp, dbErr
	}

	// (re)load the updated model.
	if err := s.store.LoadModel(); err != nil {
		return resp, err
	}

	resp.Manifest = man.Manifest
	resp.Metadata = md

	return resp, nil
}

// DeleteManifest.
func (s *Writer) DeleteManifest(ctx context.Context, req *dsw.DeleteManifestRequest) (*dsw.DeleteManifestResponse, error) {
	resp := &dsw.DeleteManifestResponse{}
	if err := validator.DeleteManifestRequest(req); err != nil {
		return resp, err
	}

	man := safe.Manifest(&dsc.Manifest{Data: []byte{}})

	md := &dsc.Metadata{
		UpdatedAt: timestamppb.Now(),
		Etag:      man.Hash(),
	}

	mod, err := v3.Load(bytes.NewReader([]byte{}))
	if err != nil {
		return resp, err
	}

	if err := mod.Validate(); err != nil {
		return resp, err
	}

	mod.Metadata = &model.Metadata{
		UpdatedAt: md.GetUpdatedAt().AsTime(),
		ETag:      md.GetEtag(),
	}

	inv := mod.Invert()

	dbErr := s.store.DB().Update(func(tx *bolt.Tx) error {
		// write manifest file byte stream.
		if err := bdb.SetKey(tx, bdb.ManifestPath, bdb.ManifestKey, man.GetData()); err != nil {
			return err
		}

		// write the model
		if _, err := bdb.SetAny(ctx, tx, bdb.ManifestPath, bdb.ModelKey, mod); err != nil {
			return err
		}

		// write the inverted model.
		if _, err := bdb.SetAny(ctx, tx, bdb.ManifestPath, bdb.ModelKey, inv); err != nil {
			return err
		}

		// write the metadata instance.
		if _, err := bdb.Set(ctx, tx, bdb.ManifestPathV3, bdb.MetadataKey, md); err != nil {
			return err
		}

		return nil
	})
	if dbErr != nil {
		return resp, dbErr
	}

	// (re)load the updated model.
	if err := s.store.LoadModel(); err != nil {
		return resp, err
	}

	return resp, nil
}

// SetObject.
func (s *Writer) SetObject(ctx context.Context, req *dsw.SetObjectRequest) (*dsw.SetObjectResponse, error) {
	resp := &dsw.SetObjectResponse{}

	if err := validator.SetObjectRequest(req); err != nil {
		return resp, err
	}

	obj := ds.Object(req.GetObject())
	if err := obj.Validate(s.store.MC()); err != nil {
		// The object violates the model.
		return resp, err
	}

	etag := obj.Hash()

	err := s.store.DB().Update(func(tx *bolt.Tx) error {
		updObj, err := ds.UpdateMetadataObject(ctx, tx, bdb.ObjectsPath, obj.Key(), req.GetObject())
		if err != nil {
			return err
		}

		// optimistic concurrency check
		ifMatchHeader := metadata.ExtractIncoming(ctx).Get(headers.IfMatch)
		// if the updReq.Etag == "" this means the this is an insert
		if ifMatchHeader != "" && updObj.GetEtag() != "" && ifMatchHeader != updObj.GetEtag() {
			return derr.ErrHashMismatch.Msgf("for object with type [%s] and id [%s]", updObj.GetType(), updObj.GetId())
		}

		if etag == updObj.GetEtag() {
			s.logger.Trace().Bytes("key", ds.Object(req.GetObject()).Key()).Str("etag-equal", etag).Msg("set_object")

			resp.Result = updObj

			return nil
		}

		updObj.Etag = etag

		objType, err := bdb.Set(ctx, tx, bdb.ObjectsPath, obj.Key(), updObj)
		if err != nil {
			return err
		}

		resp.Result = objType

		return nil
	})

	return resp, err
}

func (s *Writer) DeleteObject(ctx context.Context, req *dsw.DeleteObjectRequest) (*dsw.DeleteObjectResponse, error) {
	resp := &dsw.DeleteObjectResponse{}

	if err := validator.DeleteObjectRequest(req); err != nil {
		return resp, err
	}

	objIdent := ds.ObjectIdentifier(&dsc.ObjectIdentifier{ObjectType: req.GetObjectType(), ObjectId: req.GetObjectId()})

	if err := objIdent.Validate(s.store.MC()); err != nil {
		return resp, err
	}

	err := s.store.DB().Update(func(tx *bolt.Tx) error {
		objIdent := ds.ObjectIdentifier(&dsc.ObjectIdentifier{ObjectType: req.GetObjectType(), ObjectId: req.GetObjectId()})

		// optimistic concurrency check
		ifMatchHeader := metadata.ExtractIncoming(ctx).Get(headers.IfMatch)
		if ifMatchHeader != "" {
			obj := &dsc.Object{Type: req.GetObjectType(), Id: req.GetObjectId()}

			updObj, err := ds.UpdateMetadataObject(ctx, tx, bdb.ObjectsPath, ds.Object(obj).Key(), obj)
			if err != nil {
				return err
			}

			if ifMatchHeader != updObj.GetEtag() {
				return derr.ErrHashMismatch.Msgf("for object with type [%s] and id [%s]", updObj.GetType(), updObj.GetId())
			}
		}

		if err := bdb.Delete(ctx, tx, bdb.ObjectsPath, objIdent.Key()); err != nil {
			return err
		}

		if req.GetWithRelations() {
			// incoming object relations of object instance (result.type == incoming.subject.type && result.key == incoming.subject.key)
			if err := s.deleteRelations(ctx, bdb.RelationsSubPath, tx, objIdent.ObjectIdentifier); err != nil {
				return err
			}
			// outgoing object relations of object instance (result.type == outgoing.object.type && result.key == outgoing.object.key)
			if err := s.deleteRelations(ctx, bdb.RelationsObjPath, tx, objIdent.ObjectIdentifier); err != nil {
				return err
			}
		}

		return nil
	})

	return resp, err
}

// SetRelation.
func (s *Writer) SetRelation(ctx context.Context, req *dsw.SetRelationRequest) (*dsw.SetRelationResponse, error) {
	resp := &dsw.SetRelationResponse{}

	if err := validator.SetRelationRequest(req); err != nil {
		return resp, err
	}

	relation := ds.Relation(req.GetRelation())
	if err := relation.Validate(s.store.MC()); err != nil {
		return resp, err
	}

	etag := relation.Hash()

	err := s.store.DB().Update(func(tx *bolt.Tx) error {
		updRel, err := ds.UpdateMetadataRelation(ctx, tx, bdb.RelationsObjPath, relation.ObjKey(), req.GetRelation())
		if err != nil {
			return err
		}

		// optimistic concurrency check
		ifMatchHeader := metadata.ExtractIncoming(ctx).Get(headers.IfMatch)
		// if the updReq.Etag == "" this means the this is an insert
		if ifMatchHeader != "" && updRel.GetEtag() != "" && ifMatchHeader != updRel.GetEtag() {
			return derr.ErrHashMismatch.Msgf(
				"for relation with objectType [%s], objectId [%s], relation [%s], subjectType [%s], SubjectId [%s]",
				updRel.GetObjectType(), updRel.GetObjectId(), updRel.GetRelation(), updRel.GetSubjectType(), updRel.GetSubjectId(),
			)
		}

		if etag == updRel.GetEtag() {
			s.logger.Trace().Bytes("key", ds.Relation(req.GetRelation()).ObjKey()).Str("etag-equal", etag).Msg("set_relation")

			resp.Result = updRel

			return nil
		}

		updRel.Etag = etag

		objRel, err := bdb.Set(ctx, tx, bdb.RelationsObjPath, relation.ObjKey(), updRel)
		if err != nil {
			return err
		}

		if _, err := bdb.Set(ctx, tx, bdb.RelationsSubPath, relation.SubKey(), updRel); err != nil {
			return err
		}

		resp.Result = objRel

		return nil
	})

	return resp, err
}

func (s *Writer) DeleteRelation(ctx context.Context, req *dsw.DeleteRelationRequest) (*dsw.DeleteRelationResponse, error) {
	resp := &dsw.DeleteRelationResponse{}

	if err := validator.DeleteRelationRequest(req); err != nil {
		return resp, err
	}

	rel := &dsc.Relation{
		ObjectType:      req.GetObjectType(),
		ObjectId:        req.GetObjectId(),
		Relation:        req.GetRelation(),
		SubjectType:     req.GetSubjectType(),
		SubjectId:       req.GetSubjectId(),
		SubjectRelation: req.GetSubjectRelation(),
	}

	rid := ds.Relation(rel)
	if err := rid.Validate(s.store.MC()); err != nil {
		return resp, err
	}

	err := s.store.DB().Update(func(tx *bolt.Tx) error {
		// optimistic concurrency check
		ifMatchHeader := metadata.ExtractIncoming(ctx).Get(headers.IfMatch)
		if ifMatchHeader != "" {
			updRel, err := ds.UpdateMetadataRelation(ctx, tx, bdb.RelationsObjPath, rid.ObjKey(), rel)
			if err != nil {
				return err
			}

			if ifMatchHeader != updRel.GetEtag() {
				return derr.ErrHashMismatch.Msgf(
					"for relation with objectType [%s], objectId [%s], relation [%s], subjectType [%s], SubjectId [%s]",
					rel.GetObjectType(), rel.GetObjectId(), rel.GetRelation(), rel.GetSubjectType(), rel.GetSubjectId(),
				)
			}
		}

		if err := bdb.Delete(ctx, tx, bdb.RelationsObjPath, rid.ObjKey()); err != nil {
			return err
		}

		if err := bdb.Delete(ctx, tx, bdb.RelationsSubPath, rid.SubKey()); err != nil {
			return err
		}

		return nil
	})

	return resp, err
}

func (*Writer) deleteRelations(ctx context.Context, path bdb.Path, tx *bolt.Tx, oid *dsc.ObjectIdentifier) error {
	objIdent := ds.ObjectIdentifier(oid)

	iter, err := bdb.NewScanIterator[dsc.Relation](
		ctx, tx, path,
		bdb.WithKeyFilter(append(objIdent.Key(), ds.InstanceSeparator)),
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
