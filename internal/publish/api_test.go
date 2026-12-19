package publish_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/omnismith-apps/go-kit/omni"

	"github.com/omnismith-apps/omnistat/internal/publish"
)

// The go-kit client is the production implementation of the narrow API.
var _ publish.API = (*omni.Client)(nil)

// The narrow types are the types of the go-kit client, so that the client
// satisfies the API without a wrapper, and its errors match the sentinels.
func TestAPITypesAreTheClientTypes(t *testing.T) {
	if reflect.TypeFor[publish.Metric]() != reflect.TypeFor[omni.Metric]() {
		t.Error("publish.Metric must be omni.Metric")
	}
	if reflect.TypeFor[publish.Backfill]() != reflect.TypeFor[omni.Backfill]() {
		t.Error("publish.Backfill must be omni.Backfill")
	}
	if !errors.Is(publish.ErrNotFound, omni.ErrNotFound) {
		t.Error("publish.ErrNotFound must be omni.ErrNotFound")
	}
	if !errors.Is(publish.ErrRejected, omni.ErrValidation) {
		t.Error("publish.ErrRejected must be omni.ErrValidation")
	}
}
