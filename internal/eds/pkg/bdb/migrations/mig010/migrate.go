//nolint:dupword
package mig010

import (
	"bytes"
	"context"
	"hash/fnv"
	"strconv"

	dsc "github.com/aserto-dev/topaz/api/directory/v3/common"
	mig "github.com/aserto-dev/topaz/api/directory/v3/migrate"

	"github.com/aserto-dev/topaz/internal/azm/model"
	"github.com/aserto-dev/topaz/internal/azm/safe"
	manifest "github.com/aserto-dev/topaz/internal/azm/v3"

	"github.com/aserto-dev/topaz/internal/eds/pkg/bdb"
	"github.com/aserto-dev/topaz/internal/eds/pkg/bdb/migrations/common"

	"github.com/rs/zerolog"
	bolt "go.etcd.io/bbolt"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// mig010
//
// update:
// * move manifest artifacts and persist inverted model.
// manifest:
// 	manifest:  <byte common.Manifest>
// 	metadata:  <byte common.Metadata>
// 	model:     <byte common.Model>
// 	model-inv: <byte common.Model>
//
// * update object:
// 	convert type -> object_type
// 	convert id -> object_id
// 	remove display_name field and convert value if exists into properties.display_name
// 	remove created_at field
//
// * update relation
// 	remove created_at field
//
// store layout:
//
// _system:
// 	version: 0.0.10
//
// manifest:
// 	manifest:  <byte> manifest file byte array
// 	metadata:  <byte common.Metadata>
// 	model:     <byte> model byte array
// 	model-inv: <byte> inverted model byte array
//
// objects:
// 	key(object_type:object_id) <string> : <byte common.Object>
//
// relations_obj:
// 	key(object_type:object_id|relation|subject_type:subject_id|subject_relation) <string> : <byte common.Relation>
//
// relations_sub:
// 	key(subject_type:subject_id|relation|object_type:object_id|subject_relation) <string> : <byte common.Relation>

const (
	Version string = "0.0.10"
)

var fnMap = []func(*zerolog.Logger, *bolt.DB, *bolt.DB) error{
	common.CreateBucket(bdb.SystemPath),

	common.CreateBucket(bdb.ManifestPathV3),
	createManifest(),

	updateManifest(bdb.ManifestPathV2, bdb.ManifestPathV3),
	common.DeleteBucket(bdb.ManifestPathV2),

	common.CreateBucket(bdb.ObjectsPath),
	updateObjects(),

	common.CreateBucket(bdb.RelationsObjPath),
	common.CreateBucket(bdb.RelationsSubPath),
}

func Migrate(log *zerolog.Logger, roDB, rwDB *bolt.DB) error {
	log.Info().Str("version", Version).Msg("StartMigration")

	for _, fn := range fnMap {
		if err := fn(log, roDB, rwDB); err != nil {
			return err
		}
	}

	log.Info().Str("version", Version).Msg("FinishedMigration")

	return nil
}

//nolint:gocognit
func createManifest() func(*zerolog.Logger, *bolt.DB, *bolt.DB) error {
	return func(log *zerolog.Logger, roDB *bolt.DB, rwDB *bolt.DB) error {
		log.Info().Str("version", Version).Msg("createManifest")

		if roDB != nil {
			log.Info().Bool("roDB", roDB != nil).Msg("createManifest")
			return nil
		}

		ctx := context.Background()

		man := safe.Manifest(&dsc.Manifest{Data: []byte{}})

		md := &dsc.Metadata{
			UpdatedAt: timestamppb.Now(),
			Etag:      man.Hash(),
		}

		mod, err := manifest.Load(bytes.NewReader([]byte{}))
		if err != nil {
			return err
		}

		if err := mod.Validate(); err != nil {
			return err
		}

		mod.Metadata = &model.Metadata{
			UpdatedAt: md.GetUpdatedAt().AsTime(),
			ETag:      md.GetEtag(),
		}

		inv := mod.Invert()

		if err := rwDB.Update(func(tx *bolt.Tx) error {
			if _, err := bdb.CreateBucket(tx, bdb.ManifestPath); err != nil {
				return err
			}

			if _, err := bdb.CreateBucket(tx, bdb.ObjectsPath); err != nil {
				return err
			}

			if _, err := bdb.CreateBucket(tx, bdb.RelationsObjPath); err != nil {
				return err
			}

			if _, err := bdb.CreateBucket(tx, bdb.RelationsSubPath); err != nil {
				return err
			}

			// write manifest file byte stream.
			if err := bdb.SetKey(tx, bdb.ManifestPath, bdb.ManifestKey, man.GetData()); err != nil {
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
		}); err != nil {
			return err
		}

		return nil
	}
}

//nolint:gocognit,funlen
func updateManifest(oldPath, newPath bdb.Path) func(*zerolog.Logger, *bolt.DB, *bolt.DB) error {
	return func(log *zerolog.Logger, roDB *bolt.DB, rwDB *bolt.DB) error {
		log.Info().Str("version", Version).Msg("updateManifest")

		ctx := context.Background()

		if roDB == nil {
			log.Info().Bool("roDB", roDB == nil).Msg("updateManifest")
			return nil
		}

		if err := roDB.View(func(rtx *bolt.Tx) error {
			wtx, err := rwDB.Begin(true)
			if err != nil {
				return err
			}

			defer func() { _ = wtx.Rollback() }()

			wb, err := common.SetBucket(wtx, newPath)
			if err != nil {
				return err
			}

			body, err := bdb.Get[mig.Body33](ctx, rtx, oldPath, bdb.BodyKey)
			if err != nil {
				return err
			}

			metadata, err := bdb.Get[dsc.Metadata](ctx, rtx, oldPath, bdb.MetadataKey)
			if err != nil {
				return err
			}

			bufMan := body.GetData()

			h := fnv.New64a()
			h.Reset()
			h.Write(bufMan)
			etag := strconv.FormatUint(h.Sum64(), 10)

			if etag != metadata.GetEtag() {
				metadata.Etag = etag
			}

			mod, err := manifest.Load(bytes.NewReader(bufMan))
			if err != nil {
				return err
			}

			inv := mod.Invert()

			bufMod := bytes.Buffer{}
			if err := mod.Write(&bufMod); err != nil {
				return err
			}

			bufInv := bytes.Buffer{}
			if err := inv.Write(&bufInv); err != nil {
				return err
			}

			if err := wb.Put(bdb.ManifestKey, bufMan); err != nil {
				return err
			}

			if err := wb.Put(bdb.ModelKey, bufMod.Bytes()); err != nil {
				return err
			}

			if err := wb.Put(bdb.ModelInvKey, bufInv.Bytes()); err != nil {
				return err
			}

			if _, err := bdb.Set(ctx, wtx, bdb.ManifestPathV3, bdb.MetadataKey, metadata); err != nil {
				return err
			}

			return wtx.Commit()
		}); err != nil {
			return err
		}

		return nil
	}
}

// updateObjects, move field DisplayName into the property bag field `display_name`.
func updateObjects() func(*zerolog.Logger, *bolt.DB, *bolt.DB) error {
	return func(log *zerolog.Logger, roDB *bolt.DB, rwDB *bolt.DB) error {
		log.Info().Str("version", Version).Msg("updateObjects")

		if roDB == nil {
			log.Info().Bool("roDB", roDB == nil).Msg("updateObjects")
			return nil
		}

		if err := roDB.View(func(rtx *bolt.Tx) error {
			wtx, err := rwDB.Begin(true)
			if err != nil {
				return err
			}

			defer func() { _ = wtx.Rollback() }()

			b, err := common.SetBucket(rtx, bdb.ObjectsPath)
			if err != nil {
				return err
			}

			c := b.Cursor()
			for key, value := c.First(); key != nil; key, value = c.Next() {
				obj, err := unmarshal[mig.Object33](value)
				if err != nil {
					return err
				}

				val, err := marshal(patchObject(obj))
				if err != nil {
					return err
				}

				if err := common.SetKey(wtx, bdb.ObjectsPath, key, val); err != nil {
					return err
				}
			}

			return wtx.Commit()
		}); err != nil {
			return err
		}

		return nil
	}
}

type Message[T any] interface {
	proto.Message
	*T
}

var (
	marshalOpts = proto.MarshalOptions{
		AllowPartial:  false,
		Deterministic: false,
		UseCachedSize: false,
	}
	unmarshalOpts = proto.UnmarshalOptions{
		Merge:          false,
		AllowPartial:   false,
		DiscardUnknown: true,
		Resolver:       nil,
		RecursionLimit: 0,
		NoLazyDecoding: false,
	}
)

func marshal[T any, M Message[T]](t M) ([]byte, error) {
	return marshalOpts.Marshal(t)
}

func unmarshal[T any, M Message[T]](b []byte) (M, error) {
	var t T

	msg := M(&t)
	if err := unmarshalOpts.Unmarshal(b, msg); err != nil {
		return nil, err
	}

	return &t, nil
}

const (
	propDisplayName string = "display_name"
)

// patchObject: migrates Object.DisplayName to Objects.Properties["display_name"].
func patchObject(i *mig.Object33) *dsc.Object {
	if displayName := i.GetDisplayName(); len(displayName) > 0 { //nolint:staticcheck // Marked as deprecated
		if i.GetProperties().Fields == nil {
			i.Properties.Fields = map[string]*structpb.Value{}
		}

		i.Properties.Fields[propDisplayName] = structpb.NewStringValue(displayName)
		i.DisplayName = "" //nolint:staticcheck // Marked as deprecated
	}

	return &dsc.Object{
		Type:        i.GetType(),       //
		Id:          i.GetId(),         //
		DisplayName: "",                //nolint:staticcheck // Marked as deprecated
		Properties:  i.GetProperties(), //
		CreatedAt:   i.GetCreatedAt(),  //nolint:staticcheck // Marked as deprecated
		UpdatedAt:   i.GetUpdatedAt(),  //
		Etag:        i.GetEtag(),       //
	}
}
