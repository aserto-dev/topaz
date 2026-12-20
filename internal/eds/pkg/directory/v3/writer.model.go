package v3

import (
	"bytes"
	"context"

	dsc "github.com/aserto-dev/topaz/api/directory/v3/common"
	dsw "github.com/aserto-dev/topaz/api/directory/v3/writer"
	"github.com/aserto-dev/topaz/internal/azm/model"
	"github.com/aserto-dev/topaz/internal/azm/safe"
	man "github.com/aserto-dev/topaz/internal/azm/v3"
	"github.com/aserto-dev/topaz/internal/eds/pkg/bdb"
	"github.com/aserto-dev/topaz/internal/eds/pkg/ds"
	"github.com/aserto-dev/topaz/pkg/directory/derr"
	"github.com/aserto-dev/topaz/pkg/directory/validator"

	bolt "go.etcd.io/bbolt"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// SetManifest.
func (s *Writer) SetManifest(ctx context.Context, req *dsw.SetManifestRequest) (*dsw.SetManifestResponse, error) {
	resp := &dsw.SetManifestResponse{Manifest: &dsc.Manifest{}, Metadata: &dsc.Metadata{}}

	manifest := safe.Manifest(&dsc.Manifest{Data: req.GetData()})

	md := &dsc.Metadata{
		UpdatedAt: timestamppb.Now(),
		Etag:      manifest.Hash(),
	}

	mod, err := man.Load(bytes.NewReader(req.GetData()))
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
		stats, err := ds.CalculateStats(ctx, tx)
		if err != nil {
			return derr.ErrUnknown.Msgf("failed to calculate stats: %s", err.Error())
		}

		if err := s.store.MC().CanUpdate(mod, stats); err != nil {
			return err
		}

		// write manifest file byte stream.
		if err := bdb.SetKey(tx, bdb.ManifestPath, bdb.ManifestKey, manifest.GetData()); err != nil {
			return err
		}

		// write the model
		if _, err := bdb.SetAny(ctx, tx, bdb.ManifestPath, bdb.ModelKey, mod); err != nil {
			return err
		}

		// write the inverted model.
		if _, err := bdb.SetAny(ctx, tx, bdb.ManifestPath, bdb.ModelInvKey, inv); err != nil {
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

	resp.Manifest = manifest.Manifest
	resp.Metadata = md

	return resp, nil
}

// DeleteManifest.
//
//nolint:funlen
func (s *Writer) DeleteManifest(ctx context.Context, req *dsw.DeleteManifestRequest) (*dsw.DeleteManifestResponse, error) {
	resp := &dsw.DeleteManifestResponse{}
	if err := validator.DeleteManifestRequest(req); err != nil {
		return resp, err
	}

	manifest := safe.Manifest(&dsc.Manifest{Data: []byte{}})

	md := &dsc.Metadata{
		UpdatedAt: timestamppb.Now(),
		Etag:      manifest.Hash(),
	}

	mod, err := man.Load(bytes.NewReader([]byte{}))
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
		if err := bdb.DeleteBucket(tx, bdb.ManifestPath); err != nil {
			return err
		}

		if _, err := bdb.CreateBucket(tx, bdb.ManifestPath); err != nil {
			return err
		}

		if err := bdb.DeleteBucket(tx, bdb.ObjectsPath); err != nil {
			return err
		}

		if _, err := bdb.CreateBucket(tx, bdb.ObjectsPath); err != nil {
			return err
		}

		if err := bdb.DeleteBucket(tx, bdb.RelationsObjPath); err != nil {
			return err
		}

		if _, err := bdb.CreateBucket(tx, bdb.RelationsObjPath); err != nil {
			return err
		}

		if err := bdb.DeleteBucket(tx, bdb.RelationsSubPath); err != nil {
			return err
		}

		if _, err := bdb.CreateBucket(tx, bdb.RelationsSubPath); err != nil {
			return err
		}

		// write manifest file byte stream.
		if err := bdb.SetKey(tx, bdb.ManifestPath, bdb.ManifestKey, manifest.GetData()); err != nil {
			return err
		}

		// write the model
		if _, err := bdb.SetAny(ctx, tx, bdb.ManifestPath, bdb.ModelKey, mod); err != nil {
			return err
		}

		// write the inverted model.
		if _, err := bdb.SetAny(ctx, tx, bdb.ManifestPath, bdb.ModelInvKey, inv); err != nil {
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
