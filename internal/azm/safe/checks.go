package safe

import (
	"iter"

	dsc "github.com/aserto-dev/topaz/api/directory/v3/common"
	dsr "github.com/aserto-dev/topaz/api/directory/v3/reader"
)

type SafeChecks struct {
	*dsr.ChecksRequest
}

func Checks(i *dsr.ChecksRequest) *SafeChecks {
	if i.GetDefault() == nil {
		i.Default = &dsr.CheckRequest{}
	}

	return &SafeChecks{i}
}

// CheckRequests returns an iterator that materializes all checks in order.
func (c *SafeChecks) CheckRequests() iter.Seq[SafeCheck] {
	return func(yield func(SafeCheck) bool) {
		defaults := &dsc.RelationIdentifier{
			ObjectType:  c.GetDefault().GetObjectType(),
			ObjectId:    c.GetDefault().GetObjectId(),
			Relation:    c.GetDefault().GetRelation(),
			SubjectType: c.GetDefault().GetSubjectType(),
			SubjectId:   c.GetDefault().GetSubjectId(),
		}

		for _, check := range c.Checks {
			req := &dsr.CheckRequest{
				ObjectType:  fallback(check.GetObjectType(), defaults.GetObjectType()),
				ObjectId:    fallback(check.GetObjectId(), defaults.GetObjectId()),
				Relation:    fallback(check.GetRelation(), defaults.GetRelation()),
				SubjectType: fallback(check.GetSubjectType(), defaults.GetSubjectType()),
				SubjectId:   fallback(check.GetSubjectId(), defaults.GetSubjectId()),
			}
			if !yield(SafeCheck{req}) {
				break
			}
		}
	}
}

func fallback[T comparable](val, fallback T) T {
	var def T
	if val == def {
		return fallback
	}

	return val
}
