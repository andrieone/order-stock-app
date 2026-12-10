package service

import (
	"errors"
	"reflect"
	"testing"

	"order-stock-app/backend/internal/domain"
)

func TestNormalizeLines(t *testing.T) {
	t.Run("merges duplicates and sorts by product id", func(t *testing.T) {
		got, err := normalizeLines([]OrderLineInput{
			{ProductID: 3, Quantity: 1},
			{ProductID: 1, Quantity: 2},
			{ProductID: 3, Quantity: 4},
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := []OrderLineInput{{ProductID: 1, Quantity: 2}, {ProductID: 3, Quantity: 5}}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got %+v, want %+v", got, want)
		}
	})

	invalid := map[string][]OrderLineInput{
		"empty":         nil,
		"zero quantity": {{ProductID: 1, Quantity: 0}},
		"negative qty":  {{ProductID: 1, Quantity: -1}},
		"bad product":   {{ProductID: 0, Quantity: 1}},
	}
	for name, lines := range invalid {
		t.Run("rejects "+name, func(t *testing.T) {
			_, err := normalizeLines(lines)
			var de *domain.Error
			if !errors.As(err, &de) || de.Kind != domain.KindValidation {
				t.Errorf("err = %v, want validation error", err)
			}
		})
	}
}
