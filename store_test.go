package prezunic_test

import (
	"testing"

	"github.com/voska/prezunic"
	"github.com/voska/vtexkit/store"
)

func TestDeliveryWindowsUseBrasiliaTime(t *testing.T) {
	if !prezunic.Store.Quirks.Has(store.DeliveryWindowsBRT) {
		t.Error("zero-offset delivery windows already contain Brasília hours")
	}
}
