package plugin

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/grafana/grafana-plugin-sdk-go/backend/instancemgmt"
	"github.com/grafana/grafana-plugin-sdk-go/backend/log"
	"github.com/pinotti/libsql-datasource/pkg/models"
	"github.com/tursodatabase/libsql-client-go/libsql"
)

var (
	_ backend.QueryDataHandler      = (*Datasource)(nil)
	_ backend.CheckHealthHandler    = (*Datasource)(nil)
	_ instancemgmt.InstanceDisposer = (*Datasource)(nil)
)

// NewDatasource creates a new data source instance with its own connection
// pool. Grafana caches the instance per data source and calls Dispose when the
// settings change or the data source is deleted.
func NewDatasource(ctx context.Context, settings backend.DataSourceInstanceSettings) (instancemgmt.Instance, error) {
	pluginSettings, err := models.LoadPluginSettings(settings)
	if err != nil {
		return nil, err
	}

	dsn, err := pluginSettings.ConnectionString()
	if err != nil {
		return nil, err
	}

	db, err := openDB(dsn, pluginSettings.AuthToken())
	if err != nil {
		return nil, err
	}

	return &Datasource{
		db:     db,
		logger: log.DefaultLogger.With("datasource", settings.Name),
	}, nil
}

// openDB builds a *sql.DB backed by the libsql driver. Remote targets (Turso)
// use the auth token.
func openDB(dsn, authToken string) (*sql.DB, error) {
	if strings.HasPrefix(dsn, "file:") {
		return nil, fmt.Errorf(
			"local libsql files are not supported: use a libsql://, https:// or ws:// endpoint " +
				"(embedding a local SQLite engine would require a native driver)",
		)
	}

	opts := []libsql.Option{}
	if authToken != "" {
		opts = append(opts, libsql.WithAuthToken(authToken))
	}

	connector, err := libsql.NewConnector(dsn, opts...)
	if err != nil {
		return nil, fmt.Errorf("could not create libsql connector: %w", err)
	}

	db := sql.OpenDB(connector)
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxIdleTime(5 * time.Minute)

	return db, nil
}

// Datasource is a libsql/Turso data source instance.
type Datasource struct {
	db     *sql.DB
	logger log.Logger
}

// Dispose closes the connection pool.
func (d *Datasource) Dispose() {
	if d.db != nil {
		if err := d.db.Close(); err != nil {
			d.logger.Warn("error closing libsql connection", "error", err.Error())
		}
	}
}

// QueryData runs every query of a request and returns one response per RefID.
func (d *Datasource) QueryData(ctx context.Context, req *backend.QueryDataRequest) (*backend.QueryDataResponse, error) {
	response := backend.NewQueryDataResponse()

	for _, q := range req.Queries {
		response.Responses[q.RefID] = d.query(ctx, q)
	}

	return response, nil
}

// query executes a single query and converts it to data frames.
func (d *Datasource) query(ctx context.Context, query backend.DataQuery) backend.DataResponse {
	var qm queryModel

	if err := json.Unmarshal(query.JSON, &qm); err != nil {
		return backend.ErrDataResponse(backend.StatusBadRequest, fmt.Sprintf("json unmarshal: %v", err.Error()))
	}

	if qm.RawSQL == "" {
		return backend.ErrDataResponse(backend.StatusBadRequest, "query is empty")
	}

	qm.RawSQL = expandMacros(qm.RawSQL, query.TimeRange.From, query.TimeRange.To)

	start := time.Now()
	frames, err := d.execute(ctx, qm)
	if err != nil {
		d.logger.Error("query failed", "refId", query.RefID, "error", err.Error(), "duration", time.Since(start).String())
		return backend.ErrDataResponse(backend.StatusBadRequest, err.Error())
	}

	d.logger.Debug("query executed", "refId", query.RefID, "frames", len(frames), "duration", time.Since(start).String())

	return backend.DataResponse{Frames: frames}
}

// CheckHealth verifies that the data source can reach the database.
func (d *Datasource) CheckHealth(ctx context.Context, req *backend.CheckHealthRequest) (*backend.CheckHealthResult, error) {
	settings, err := models.LoadPluginSettings(*req.PluginContext.DataSourceInstanceSettings)
	if err != nil {
		return &backend.CheckHealthResult{
			Status:  backend.HealthStatusError,
			Message: "Unable to load settings: " + err.Error(),
		}, nil
	}

	if dsn, err := settings.ConnectionString(); err != nil {
		return &backend.CheckHealthResult{
			Status:  backend.HealthStatusError,
			Message: err.Error(),
		}, nil
	} else if !isRemote(dsn) && settings.AuthToken() != "" {
		// Not an error: the token is simply unused for embedded databases.
		d.logger.Debug("auth token ignored for embedded libsql connection", "url", dsn)
	}

	if d.db == nil {
		return &backend.CheckHealthResult{
			Status:  backend.HealthStatusError,
			Message: "Database connection is not initialized",
		}, nil
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	var version string
	if err := d.db.QueryRowContext(ctx, "select sqlite_version()").Scan(&version); err != nil {
		return &backend.CheckHealthResult{
			Status:  backend.HealthStatusError,
			Message: fmt.Sprintf("Could not connect to libsql: %s", err.Error()),
		}, nil
	}

	return &backend.CheckHealthResult{
		Status:  backend.HealthStatusOk,
		Message: fmt.Sprintf("Connected to libsql (SQLite %s)", version),
	}, nil
}

func isRemote(dsn string) bool {
	for _, prefix := range []string{"libsql:", "http://", "https://", "ws://", "wss://"} {
		if strings.HasPrefix(dsn, prefix) {
			return true
		}
	}
	return false
}
