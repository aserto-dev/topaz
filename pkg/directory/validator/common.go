package validator

import (
	dsc3 "github.com/aserto-dev/topaz/api/directory/v3/common"
	"github.com/aserto-dev/topaz/internal/azm/paging"
)

func PaginationRequest(msg *dsc3.PaginationRequest) error {
	if msg == nil {
		return nil
	}

	if err := paging.CheckPageSize(msg.GetSize()); err != nil {
		return err
	}

	return nil
}
