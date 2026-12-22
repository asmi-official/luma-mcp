package data

import (
	"errors"
	"os"

	"luma-mcp/internal/config"
)

const defaultMaxRows = 500

// Settings of the semantic layer (semantic/ of this repo, Cube Core).
type Settings struct {
	// URL of Cube's REST API, e.g. http://cube:4000/cubejs-api (CUBE_API_URL). Empty: the data tools say the semantic
	// layer is not set up.
	URL string
	// Secret is Cube's CUBEJS_API_SECRET (CUBE_API_SECRET): it signs the token carrying the environment and who asks.
	Secret string
	// MaxRows a query may return (DATA_MAX_ROWS); Cube caps them again (500 user, 5000 developer).
	MaxRows int
}

// LoadSettings reads the module's settings from the environment (after config.Load has read .env).
func LoadSettings() (Settings, error) {
	maxRows, err := config.Int("DATA_MAX_ROWS", defaultMaxRows)
	s := Settings{URL: os.Getenv("CUBE_API_URL"), Secret: os.Getenv("CUBE_API_SECRET"), MaxRows: maxRows}
	if s.URL != "" && len(s.Secret) < 32 {
		err = errors.Join(err, errors.New("CUBE_API_SECRET must be 32 characters or more when CUBE_API_URL is set"))
	}
	return s, err
}
