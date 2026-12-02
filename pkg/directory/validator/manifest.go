package validator

import (
	"errors"

	dsc "github.com/aserto-dev/topaz/api/directory/v3/common"
	dsm "github.com/aserto-dev/topaz/api/directory/v3/model"
	dsr "github.com/aserto-dev/topaz/api/directory/v3/reader"
	dsw "github.com/aserto-dev/topaz/api/directory/v3/writer"
	"github.com/aserto-dev/topaz/pkg/directory/gateway/model/v3"
)

func GetManifestRequest(msg *dsr.GetManifestRequest) error {
	return nil
}

func GetModelRequest(msg *dsr.GetModelRequest) error {
	return nil
}

func SetManifestRequest(msg *dsw.SetManifestRequest) error {
	return nil
}

func DeleteManifestRequest(msg *dsw.DeleteManifestRequest) error {
	return nil
}

func Manifest(msg *dsc.Manifest) error {
	return nil
}

func Model(msg *dsc.Model) error {
	return nil
}

func Metadata(msg *dsc.Metadata) error {
	return nil
}

var ErrBodyDataSize = errors.New("data size exceeds max chunk size of 65536 bytes")

func Body(msg *dsm.Body) error {
	if msg == nil {
		return nil
	}

	if len(msg.GetData()) > model.MaxChunkSizeBytes {
		return ErrBodyDataSize
	}

	return nil
}
