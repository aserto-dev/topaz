package tests_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	dsc "github.com/aserto-dev/topaz/api/directory/v3/common"
	dsr "github.com/aserto-dev/topaz/api/directory/v3/reader"
	dsw "github.com/aserto-dev/topaz/api/directory/v3/writer"
	"github.com/aserto-dev/topaz/internal/eds/pkg/server"
	"github.com/aserto-dev/topaz/internal/fs"

	"github.com/google/go-cmp/cmp"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v4"
)

func TestManifestV3(t *testing.T) {
	client, closer := testInit()
	t.Cleanup(closer)

	manifest, err := os.ReadFile("./manifest_v3_test.yaml")
	require.NoError(t, err)

	t.Run("set-manifest", testSetManifest(client, manifest))
	t.Run("get-manifest", testGetManifest(client, "./manifest_v3_test.yaml"))
	t.Run("get-model", testGetModel(client))
	t.Run("delete-manifest", testDeleteManifest(client))
}

func TestManifestDiff(t *testing.T) {
	client, closer := testInit()
	t.Cleanup(closer)

	m1, err := os.ReadFile("./manifest_v3_test.yaml")
	require.NoError(t, err)

	require.NoError(t, setManifest(client, m1))
	require.NoError(t, loadData(client, "./diff_test.json"))

	tests := []struct {
		name     string
		manifest string
		check    func(*require.Assertions, error)
	}{
		{
			"delete object in use", removeObjectInUse, func(assert *require.Assertions, err error) {
				assert.Error(err)
				assert.ErrorContains(err, "object type in use: user")
			},
		},
		{
			"delete relation in use", removeRelationInUse, func(assert *require.Assertions, err error) {
				assert.Error(err)
				assert.ErrorContains(err, "relation type in use: user#manager")
			},
		},
		{
			"delete direct assignment in use", removeDirectAssignemntInUse, func(assert *require.Assertions, err error) {
				assert.Error(err)
				assert.ErrorContains(err, "relation type in use: user#manager@user")
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(tt *testing.T) {
			assert := require.New(tt)
			err := setManifest(client, []byte(test.manifest))
			test.check(assert, err)
		})
	}
}

func testSetManifest(client *server.TestEdgeClient, manifest []byte) func(*testing.T) {
	return func(t *testing.T) {
		require.NoError(t, setManifest(client, manifest))
	}
}

func setManifest(client *server.TestEdgeClient, manifest []byte) error {
	_, err := client.V3.Writer.SetManifest(context.Background(), &dsw.SetManifestRequest{Data: manifest})

	return err
}

func getManifest(client *server.TestEdgeClient) ([]byte, error) {
	resp, err := client.V3.Reader.GetManifest(context.Background(), &dsr.GetManifestRequest{})
	if err != nil {
		return nil, err
	}

	return resp.GetManifest().GetData(), nil
}

func testGetManifest(client *server.TestEdgeClient, manifest string) func(*testing.T) {
	return func(t *testing.T) {
		data, err := getManifest(client)
		require.NoError(t, err)

		tempManifest := filepath.Join(os.TempDir(), "manifest.yaml")
		if err := os.WriteFile(tempManifest, data, fs.FileModeOwnerRW); err != nil {
			require.NoError(t, err)
		}

		var org, res map[string]any

		testMarshalManifest(t, manifest, org)
		testMarshalManifest(t, tempManifest, res)

		if diff := cmp.Diff(org, res); diff != "" {
			fmt.Printf("Configs mismatch (-left +right):\n%s", diff)
			t.Log(diff)
		}
	}
}

func testMarshalManifest(t *testing.T, file string, manifest map[string]any) {
	t.Helper()

	r, err := os.Open(file)
	require.NoError(t, err)

	left := bytes.Buffer{}
	if _, err := left.ReadFrom(r); err != nil {
		require.NoError(t, err)
	}

	if err := yaml.Unmarshal(left.Bytes(), &manifest); err != nil {
		require.NoError(t, err)
	}
}

func testGetModel(client *server.TestEdgeClient) func(*testing.T) {
	return func(t *testing.T) {
		ctx := t.Context()
		resp, err := client.V3.Reader.GetModel(ctx, &dsr.GetModelRequest{})
		require.NoError(t, err)

		buf, err := resp.GetModel().GetData().MarshalJSON()
		require.NoError(t, err)

		tempModel := filepath.Join(os.TempDir(), "model.json")
		if err := os.WriteFile(tempModel, buf, fs.FileModeOwnerRW); err != nil {
			require.NoError(t, err)
		}

		fmt.Println(tempModel)
	}
}

func testDeleteManifest(client *server.TestEdgeClient) func(*testing.T) {
	return func(t *testing.T) {
		require.NoError(t, deleteManifest(client))
	}
}

func deleteManifest(client *server.TestEdgeClient) error {
	_, err := client.V3.Writer.DeleteManifest(context.Background(), &dsw.DeleteManifestRequest{})
	return err
}

type testData struct {
	Objects   []*dsc.Object   `json:"objects"`
	Relations []*dsc.Relation `json:"relations"`
}

func loadData(client *server.TestEdgeClient, dataFile string) error {
	bin, err := os.ReadFile(dataFile)
	if err != nil {
		return err
	}

	var td testData
	if err := json.Unmarshal(bin, &td); err != nil {
		return err
	}

	ctx := context.Background()

	for _, obj := range td.Objects {
		if _, err := client.V3.Writer.SetObject(ctx, &dsw.SetObjectRequest{Object: obj}); err != nil {
			return err
		}
	}

	for _, rel := range td.Relations {
		if _, err := client.V3.Writer.SetRelation(ctx, &dsw.SetRelationRequest{Relation: rel}); err != nil {
			return err
		}
	}

	return nil
}

const (
	removeObjectInUse = `
model:
  version: 3

types: {}
`

	removeRelationInUse = `
model:
  version: 3

types:
  user: {}
`

	removeDirectAssignemntInUse = `
model:
  version: 3

types:
  user:
    relations:
      manager: group

  group:
    relations:
      member: user
`
)
