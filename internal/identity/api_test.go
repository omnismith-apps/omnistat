package identity_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/omnismith-apps/go-kit/omni"

	"github.com/omnismith-apps/omnistat/internal/identity"
)

// The go-kit client is the production implementation of the narrow API.
var _ identity.API = (*omni.Client)(nil)

// The narrow type is the type of the go-kit client, so that the client
// satisfies the API without a wrapper, and its errors match the sentinel.
func TestAPITypesAreTheClientTypes(t *testing.T) {
	if reflect.TypeFor[identity.EntitySummary]() != reflect.TypeFor[omni.EntitySummary]() {
		t.Error("identity.EntitySummary must be omni.EntitySummary")
	}
	if !errors.Is(identity.ErrKeyTaken, omni.ErrKeyTaken) {
		t.Error("identity.ErrKeyTaken must be omni.ErrKeyTaken")
	}
}
