package manifest_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	client "github.com/aserto-dev/topaz/api/client"
	dsc "github.com/aserto-dev/topaz/api/client/ds/v3"
	dsr "github.com/aserto-dev/topaz/api/directory/v3/reader"
	dsw "github.com/aserto-dev/topaz/api/directory/v3/writer"

	"github.com/aserto-dev/topaz/internal/fs"
	"github.com/aserto-dev/topaz/topaz/x"
	assets_test "github.com/aserto-dev/topaz/topazd/tests/assets"
	tc "github.com/aserto-dev/topaz/topazd/tests/common"

	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

func TestManifest(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())

	t.Logf("\nTEST CONTAINER IMAGE: %q\n", tc.TestImage())

	req := testcontainers.ContainerRequest{
		Image:        tc.TestImage(),
		ExposedPorts: []string{"9292/tcp"},
		Env: map[string]string{
			x.EnvTopazCertsDir:     x.DefCertsDir,
			x.EnvTopazDBDir:        x.DefDBDir,
			x.EnvTopazDecisionsDir: x.DefDecisionsDir,
		},
		Files: []testcontainers.ContainerFile{
			{
				Reader:            assets_test.ConfigWithTLSReader(),
				ContainerFilePath: tc.TestConfigFilePath,
				FileMode:          int64(fs.FileModeOwnerRWX),
			},
		},
		WaitingFor: wait.ForAll(
			wait.ForExposedPort(),
			wait.ForLog("Starting 0.0.0.0:9292 gRPC server"),
		).WithStartupTimeoutDefault(tc.TestStartupTimeout),
	}

	topaz, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          false,
	})
	require.NoError(t, err)

	if err := topaz.Start(ctx); err != nil {
		require.NoError(t, err)
	}

	t.Cleanup(func() {
		testcontainers.CleanupContainer(t, topaz)
		cancel()
	})

	grpcAddr, err := tc.MappedAddr(ctx, topaz, "9292")
	require.NoError(t, err)

	t.Run("testManifest", testManifest(ctx, grpcAddr))
}

func testManifest(ctx context.Context, addr string) func(*testing.T) {
	return func(t *testing.T) {
		opts := []client.ConnectionOption{
			client.WithAddr(addr),
			client.WithInsecure(true),
		}

		dsClient, err := dsc.New(opts...)
		require.NoError(t, err)
		t.Cleanup(func() { _ = dsClient.Close() })

		ctx, cancel := context.WithCancel(ctx)
		t.Cleanup(cancel)

		setResp, err := dsClient.Writer.SetManifest(ctx, &dsw.SetManifestRequest{Data: assets_test.ManifestBytes()})
		require.NoError(t, err)
		require.NotNil(t, setResp)
		require.NotNil(t, setResp.GetManifest())
		require.NotNil(t, setResp.GetMetadata())

		tmpDir := t.TempDir()
		w, err := os.Create(filepath.Join(tmpDir, "manifest.new.yaml"))
		require.NoError(t, err)
		t.Cleanup(func() { _ = w.Close() })

		// get manifest from store
		getResp, err := dsClient.Reader.GetManifest(ctx, &dsr.GetManifestRequest{})
		require.NoError(t, err)
		require.NotNil(t, getResp)
		require.NotNil(t, getResp.GetManifest())
		require.NotNil(t, getResp.GetMetadata())

		bytesSend := len(assets_test.ManifestBytes())
		bytesRecv := len(getResp.GetManifest().GetData())
		require.Equal(t, bytesSend, bytesRecv)

		// delete manifest
		delResp, err := dsClient.Writer.DeleteManifest(ctx, &dsw.DeleteManifestRequest{})
		require.NoError(t, err)
		require.NotNil(t, delResp)

		// delete deleted manifest should not result in an error
		delResp2, err := dsClient.Writer.DeleteManifest(ctx, &dsw.DeleteManifestRequest{})
		require.NoError(t, err)
		require.NotNil(t, delResp2)

		// getManifest should not fail, but return an empty manifest.
		getResp2, err := dsClient.Reader.GetManifest(ctx, &dsr.GetManifestRequest{})
		require.NoError(t, err)
		require.NotNil(t, getResp2)
		require.NotNil(t, getResp2.GetManifest())
		require.NotNil(t, getResp2.GetMetadata())
	}
}
