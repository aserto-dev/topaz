package safe

import (
	"bytes"
	"hash/fnv"
	"strconv"

	dsc3 "github.com/aserto-dev/topaz/api/directory/v3/common"
	v3 "github.com/aserto-dev/topaz/internal/azm/v3"
)

type SafeManifest struct {
	*dsc3.Manifest
}

func Manifest(i *dsc3.Manifest) *SafeManifest { return &SafeManifest{i} }

func (i *SafeManifest) Validate() error {
	model, err := v3.Load(bytes.NewReader(i.GetData()))
	if err != nil {
		return err
	}

	if err := model.Validate(); err != nil {
		return err
	}

	return nil
}

func (i *SafeManifest) Hash() string {
	h := fnv.New64a()
	h.Reset()

	if _, err := h.Write(i.GetData()); err != nil {
		return DefaultHash
	}

	return strconv.FormatUint(h.Sum64(), 10)
}
