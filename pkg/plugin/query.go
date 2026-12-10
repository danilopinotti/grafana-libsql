package plugin

// Query formats supported by the data source.
const (
	// FormatTable returns every row in a single table frame, keeping the
	// database column types.
	FormatTable = "table"

	// FormatTimeSeries returns a wide time series frame, using the configured
	// time column as the index and every numeric column as a series.
	FormatTimeSeries = "time_series"
)

// queryModel is the JSON sent by the frontend for each query target.
type queryModel struct {
	RawSQL string `json:"rawSql"`

	// Format is either "table" (default) or "time_series".
	Format string `json:"format"`

	// TimeColumn is the name of the time column used by the time_series
	// format. When empty it is auto-detected.
	TimeColumn string `json:"timeColumn"`
}
