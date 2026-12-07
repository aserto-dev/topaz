package ds

import (
	"bytes"

	"github.com/aserto-dev/topaz/api/directory/v3/common"
	"github.com/aserto-dev/topaz/api/directory/v3/reader"
	"github.com/aserto-dev/topaz/internal/azm/paging"
	"github.com/aserto-dev/topaz/internal/builtins"

	"github.com/open-policy-agent/opa/v1/ast"
	"github.com/open-policy-agent/opa/v1/rego"
	"github.com/open-policy-agent/opa/v1/types"
	"github.com/samber/lo"
	"google.golang.org/protobuf/proto"
)

// RegisterRelations - ds.relations.
func RegisterRelations(fnName string, dr func() (reader.ReaderClient, error)) (*rego.Function, rego.Builtin1) {
	return &rego.Function{
			Name:    fnName,
			Decl:    types.NewFunction(types.Args(types.A), types.A),
			Memoize: true,
		},
		func(bctx rego.BuiltinContext, op1 *ast.Term) (*ast.Term, error) {
			if op1.StringLength() == emptyObjectLen && op1.String() == emptyObjectStr {
				return relationsTemplate()
			}

			var args reader.ListRelationsRequest

			dsr, err := dr()
			if err != nil {
				builtins.TraceError(&bctx, fnName, err)
				return nil, err
			}

			if err := ast.As(op1.Value, &args); err != nil {
				builtins.TraceError(&bctx, fnName, err)
				return nil, err
			}

			args.Page = &common.PaginationRequest{Size: paging.DefaultPageSize, Token: ""}

			resp := &reader.ListRelationsResponse{}

			for {
				r, err := dsr.ListRelations(bctx.Context, &args)
				if err != nil {
					builtins.TraceError(&bctx, fnName, err)
					return nil, err
				}

				resp.Results = append(resp.GetResults(), r.GetResults()...)
				resp.Objects = lo.Assign(resp.GetObjects(), r.GetObjects())

				if r.GetPage().GetNextToken() == "" {
					break
				}

				args.Page.Token = r.GetPage().GetNextToken()
			}

			buf := new(bytes.Buffer)

			var result proto.Message
			if resp.Results != nil {
				result = resp
			}

			if err := builtins.ProtoToBuf(buf, result); err != nil {
				return nil, err
			}

			v, err := ast.ValueFromReader(buf)
			if err != nil {
				return nil, err
			}

			return ast.NewTerm(v), nil
		}
}

//nolint:goconst
func relationsTemplate() (*ast.Term, error) {
	t := map[string]any{
		"object_type":                 "",
		"object_id":                   "",
		"relation":                    "",
		"subject_type":                "",
		"subject_id":                  "",
		"subject_relation":            "",
		"with_objects":                false,
		"with_empty_subject_relation": false,
	}

	val, err := ast.InterfaceToValue(t)
	if err != nil {
		return nil, err
	}

	return ast.NewTerm(val), nil
}
