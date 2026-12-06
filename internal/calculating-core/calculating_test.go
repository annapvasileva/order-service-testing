package calculatingcore

import "testing"

// Общий вес заказа равен сумме весов товаров в граммах.
func TestTotalWeight(t *testing.T) {
	tests := []struct {
		name  string
		items []Item
		want  Gramm
	}{
		{
			name:  "single item",
			items: []Item{{Weight: 3000}},
			want:  3000,
		},
		{
			name:  "multiple items",
			items: []Item{{Weight: 3000}, {Weight: 2000}},
			want:  5000,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := totalWeight(tt.items); got != tt.want {
				t.Errorf("totalWeight(%v) = %d, want %d", tt.items, got, tt.want)
			}
		})
	}
}

// Каждый начатый килограмм сверх 5 кг стоит 50.
func TestWeightSurcharge(t *testing.T) {
	tests := []struct {
		name   string
		weight Gramm
		want   Tugric
	}{
		{name: "below threshold", weight: 4999, want: 0},
		{name: "at threshold", weight: 5000, want: 0},
		{name: "one gram over threshold", weight: 5001, want: 50},
		{name: "partial extra kilogram", weight: 5500, want: 50},
		{name: "full extra kilogram", weight: 6000, want: 50},
		{name: "second extra kilogram started", weight: 6001, want: 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := weightSurcharge(tt.weight); got != tt.want {
				t.Errorf("weightSurcharge(%d) = %d, want %d", tt.weight, got, tt.want)
			}
		})
	}
}

// Вес ровно 30 кг, больший вес превышает лимит.
func TestIsOverflow(t *testing.T) {
	tests := []struct {
		name   string
		weight Gramm
		want   bool
	}{
		{name: "below limit", weight: 29999, want: false},
		{name: "at limit", weight: 30000, want: false},
		{name: "one gram over limit", weight: 30001, want: true},
		{name: "31 kilograms", weight: 31000, want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isOverflow(tt.weight); got != tt.want {
				t.Errorf("isOverflow(%d) = %t, want %t", tt.weight, got, tt.want)
			}
		})
	}
}

// Достаточно одного товара, доступного только для самовывоза.
func TestHasPickupOnly(t *testing.T) {
	tests := []struct {
		name  string
		items []Item
		want  bool
	}{
		{
			name:  "no pickup only items",
			items: []Item{{PickupOnly: false}, {PickupOnly: false}},
			want:  false,
		},
		{
			name:  "last item is pickup only",
			items: []Item{{PickupOnly: false}, {PickupOnly: true}},
			want:  true,
		},
		{
			name:  "first item is pickup only",
			items: []Item{{PickupOnly: true}, {PickupOnly: false}},
			want:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := hasPickupOnly(tt.items); got != tt.want {
				t.Errorf("hasPickupOnly(%v) = %t, want %t", tt.items, got, tt.want)
			}
		})
	}
}
