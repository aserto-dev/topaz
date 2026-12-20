package edge

import (
	"time"
)

const (
	PluginName    string = "aserto_edge"
	syncScheduler string = "scheduler"
	syncOnDemand  string = "on-demand"
	syncTask      string = "sync-task"
	status        string = "status"
	started       string = "started"
	finished      string = "finished"
)

type SyncMode int32

const (
	// SyncModeUnknown nothing selected (default initialization value).
	SyncModeUnknown SyncMode = 0
	// SyncModeFull full sync, requests full export of source, contains new and updated elements only.
	SyncModeFull SyncMode = 1
	// SyncModeDiff full sync with differential, removing items deleted in source from target.
	SyncModeDiff SyncMode = 2
	// SyncModeWatermark watermark sync, pulls all new and updated data since last watermark.
	SyncModeWatermark SyncMode = 4
	// SyncModeManifest manifest sync, pulls manifest from source and applies to target when etags are different.
	SyncModeManifest SyncMode = 8
)

type Config struct {
	Enabled           bool              `json:"enabled"`             //
	Addr              string            `json:"addr"`                //
	APIKey            string            `json:"apikey"`              //
	Timeout           int               `json:"timeout"`             // timeout in seconds.
	SyncInterval      int               `json:"sync_interval"`       // interval in minutes.
	Insecure          bool              `json:"insecure"`            //
	ConnectionTimeout time.Duration     `json:"-"`                   // mapped at runtime to timeout * time.Second.
	PageSize          int               `json:"page_size,omitempty"` // deprecated: no longer used.
	ClientCertPath    string            `json:"client_cert_path"`    //
	ClientKeyPath     string            `json:"client_key_path"`     //
	CACertPath        string            `json:"ca_cert_path"`        //
	NoTLS             bool              `json:"no_tls"`              //
	NoProxy           bool              `json:"no_proxy"`            //
	Headers           map[string]string `json:"headers"`             //
}

type Plugin struct {
	// ctx         context.Context
	// cancel      context.CancelFunc
	// manager     *plugins.Manager
	// logger      *zerolog.Logger
	// config      *Config
	// topazConfig *topaz.Config
	// syncNow     chan SyncMode
}
