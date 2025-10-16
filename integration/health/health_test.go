package integration

import (
	"music-album-api-mvc/pkg"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Check server health
func TestPing(t *testing.T) {
	endpoint := pkg.GetEndPoint("/health")
	res, err := http.Get(endpoint)
	assert.Nil(t, err)
	assert.Equal(t, 200, res.StatusCode)
}
