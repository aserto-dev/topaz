package validator

import (
	dsc "github.com/aserto-dev/topaz/api/directory/v3/common"
	dsr "github.com/aserto-dev/topaz/api/directory/v3/reader"
	dsw "github.com/aserto-dev/topaz/api/directory/v3/writer"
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
