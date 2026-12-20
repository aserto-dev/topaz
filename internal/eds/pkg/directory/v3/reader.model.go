package v3

import (
	"bytes"
	"context"
	"encoding/json"

	dsc "github.com/aserto-dev/topaz/api/directory/v3/common"
	dsr "github.com/aserto-dev/topaz/api/directory/v3/reader"
	mod "github.com/aserto-dev/topaz/internal/azm/model"
	"github.com/aserto-dev/topaz/internal/eds/pkg/bdb"
	"github.com/aserto-dev/topaz/pkg/directory/pb"

	bolt "go.etcd.io/bbolt"
	"google.golang.org/grpc/metadata"
)

// GetManifest.
func (s *Reader) GetManifest(ctx context.Context, req *dsr.GetManifestRequest) (*dsr.GetManifestResponse, error) {
	resp := &dsr.GetManifestResponse{Manifest: &dsc.Manifest{}, Metadata: &dsc.Metadata{}}

	err := s.store.DB().View(func(tx *bolt.Tx) error {
		manBuf, err := bdb.GetKey(tx, bdb.ManifestPath, bdb.ManifestKey)
		if err != nil {
			return err
		}

		resp.Manifest.Data = manBuf

		metadata, err := bdb.Get[dsc.Metadata](ctx, tx, bdb.ManifestPath, bdb.MetadataKey)
		if err != nil {
			return err
		}

		resp.Metadata = metadata

		return nil
	})

	return resp, err
}

// GetModel.
func (s *Reader) GetModel(ctx context.Context, req *dsr.GetModelRequest) (*dsr.GetModelResponse, error) {
	resp := &dsr.GetModelResponse{Model: &dsc.Model{Data: pb.NewStruct()}}

	md, ok := metadata.FromIncomingContext(ctx)
	_, _ = md, ok

	err := s.store.DB().View(func(tx *bolt.Tx) error {
		modBuf, err := bdb.GetKey(tx, bdb.ManifestPath, bdb.ModelKey)
		if err != nil {
			return err
		}

		metadata, err := bdb.Get[dsc.Metadata](ctx, tx, bdb.ManifestPath, bdb.MetadataKey)
		if err != nil {
			return err
		}

		model, err := mod.New(bytes.NewReader(modBuf))
		if err != nil {
			return err
		}

		if model.Metadata == nil {
			model.Metadata = &mod.Metadata{
				UpdatedAt: metadata.GetUpdatedAt().AsTime(),
				ETag:      metadata.GetEtag(),
			}
		}

		b, err := json.Marshal(model)
		if err != nil {
			return err
		}

		resp.GetModel().GetData().UnmarshalJSON(b)

		return nil
	})

	return resp, err
}
