package userbus_test

import (
	"testing"

	"github.com/jay/dataform-cli/business/domain/userbus"
)

func TestNewBusiness(t *testing.T) {
	bus := userbus.NewBusiness()
	if bus == nil {
		t.Error("expected business instance, got nil")
	}
}