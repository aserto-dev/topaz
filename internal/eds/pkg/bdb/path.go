//nolint:dupword
package bdb

// store layout:
//
// _system:
// 	version: 0.0.10
//
// manifest:
// 	manifest:   <byte> (manifest file byte array)
// 	metadata:   <byte> (common.Metadata)
// 	model:      <byte> (model byte array)
// 	model-inv:  <byte> (inverted model byte array)
//
// objects:
// 	key(object_type:object_id) <string> : <byte common.Object>
//
// relations_obj:
// 	key(object_type:object_id|relation|subject_type:subject_id|subject_relation) <string> : <byte common.Relation>
//
// relations_sub:
// 	key(subject_type:subject_id|relation|object_type:object_id|subject_relation) <string> : <byte common.Relation>

type (
	Path []string
	Key  []byte
)

var (
	SystemPath       Path = []string{"_system"}       // _system path
	VersionKey       Key  = []byte("version")         // _system.version key
	ManifestPath     Path = ManifestPathV3            // current manifest path
	ManifestPathV3   Path = []string{"manifest"}      // manifest path (v0.0.10+)
	ManifestKey      Key  = []byte("manifest")        // manifest.manifest key
	MetadataKey      Key  = []byte("metadata")        // manifest.metadata key
	ModelKey         Key  = []byte("model")           // manifest.model key
	ModelInvKey      Key  = []byte("model-inv")       // manifest.model-inv key
	ObjectsPath      Path = []string{"objects"}       // objects path
	RelationsSubPath Path = []string{"relations_sub"} // relation subject ordered path
	RelationsObjPath Path = []string{"relations_obj"} // relation object ordered path
)

// obsolete values used by migrations.
var (
	ManifestPathV1    Path = []string{"_manifest", "default", "0.0.1"} // migration path V1, OBSOLETE per migration 0.0.8
	ManifestPathV2    Path = []string{"_manifest", "default"}          // migration path V2
	ObjectTypesPath   Path = []string{"object_types"}                  // OBSOLETE
	PermissionsPath   Path = []string{"permissions"}                   // OBSOLETE
	RelationTypesPath Path = []string{"relation_types"}                // OBSOLETE
	BodyKey           Key  = []byte("body")                            // _manifest.default.body key
)
