package packaging

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPackageFactory(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		packageType string
		wantErr     bool
		wantType    string
	}{
		{
			name:        "empty package",
			packageType: "",
			wantErr:     false,
			wantType:    "",
		},
		{
			name:        "bag package",
			packageType: "bag",
			wantErr:     false,
			wantType:    "bag",
		},
		{
			name:        "box package",
			packageType: "box",
			wantErr:     false,
			wantType:    "box",
		},
		{
			name:        "film package",
			packageType: "film",
			wantErr:     false,
			wantType:    "film",
		},
		{
			name:        "invalid package",
			packageType: "invalid",
			wantErr:     true,
			wantType:    "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			pkg, err := PackageFactory(tt.packageType)
			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, pkg)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, pkg)
				assert.Equal(t, tt.wantType, pkg.GetType())
			}
		})
	}
}

func TestBag_Apply(t *testing.T) {
	t.Parallel()
	bag := &Bag{}

	tests := []struct {
		name      string
		order     *Order
		wantErr   bool
		wantPrice float64
	}{
		{
			name:      "light order",
			order:     &Order{Weight: 5, Price: 100},
			wantErr:   false,
			wantPrice: 105,
		},
		{
			name:      "heavy order",
			order:     &Order{Weight: 15, Price: 100},
			wantErr:   true,
			wantPrice: 100,
		},
		{
			name:      "borderline weight",
			order:     &Order{Weight: 10, Price: 100},
			wantErr:   true,
			wantPrice: 100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := bag.Apply(tt.order)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			assert.Equal(t, tt.wantPrice, tt.order.Price)
		})
	}
}

func TestBox_Apply(t *testing.T) {
	t.Parallel()
	box := &Box{}

	tests := []struct {
		name      string
		order     *Order
		wantErr   bool
		wantPrice float64
	}{
		{
			name:      "light order",
			order:     &Order{Weight: 15, Price: 100},
			wantErr:   false,
			wantPrice: 120,
		},
		{
			name:      "heavy order",
			order:     &Order{Weight: 35, Price: 100},
			wantErr:   true,
			wantPrice: 100,
		},
		{
			name:      "borderline weight",
			order:     &Order{Weight: 30, Price: 100},
			wantErr:   true,
			wantPrice: 100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := box.Apply(tt.order)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			assert.Equal(t, tt.wantPrice, tt.order.Price)
		})
	}
}

func TestFilm_Apply(t *testing.T) {
	t.Parallel()
	film := &Film{}

	tests := []struct {
		name      string
		order     *Order
		wantErr   bool
		wantPrice float64
	}{
		{
			name:      "any weight order",
			order:     &Order{Weight: 50, Price: 100},
			wantErr:   false,
			wantPrice: 101,
		},
		{
			name:      "zero weight order",
			order:     &Order{Weight: 0, Price: 100},
			wantErr:   false,
			wantPrice: 101,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := film.Apply(tt.order)
			assert.NoError(t, err)
			assert.Equal(t, tt.wantPrice, tt.order.Price)
		})
	}
}

func TestEmptyPackage_Apply(t *testing.T) {
	t.Parallel()
	empty := &EmptyPackage{}

	tests := []struct {
		name      string
		order     *Order
		wantErr   bool
		wantPrice float64
	}{
		{
			name:      "any order",
			order:     &Order{Weight: 50, Price: 100},
			wantErr:   false,
			wantPrice: 100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := empty.Apply(tt.order)
			assert.NoError(t, err)
			assert.Equal(t, tt.wantPrice, tt.order.Price)
		})
	}
}

func TestDefaultComboStrategy_IsValidCombo(t *testing.T) {
	t.Parallel()
	strategy := NewDefaultComboStrategy()

	tests := []struct {
		name  string
		types []string
		want  bool
	}{
		{
			name:  "empty combo",
			types: []string{},
			want:  true,
		},
		{
			name:  "single empty",
			types: []string{""},
			want:  true,
		},
		{
			name:  "single bag",
			types: []string{"bag"},
			want:  true,
		},
		{
			name:  "single box",
			types: []string{"box"},
			want:  true,
		},
		{
			name:  "single film",
			types: []string{"film"},
			want:  true,
		},
		{
			name:  "valid combo bag+film",
			types: []string{"bag", "film"},
			want:  true,
		},
		{
			name:  "valid combo box+film",
			types: []string{"box", "film"},
			want:  true,
		},
		{
			name:  "invalid combo bag+box",
			types: []string{"bag", "box"},
			want:  false,
		},
		{
			name:  "invalid combo film+bag",
			types: []string{"film", "bag"},
			want:  false,
		},
		{
			name:  "invalid combo three items",
			types: []string{"bag", "film", "box"},
			want:  false,
		},
		{
			name:  "invalid single type",
			types: []string{"invalid"},
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			result := strategy.IsValidCombo(tt.types)
			assert.Equal(t, tt.want, result)
		})
	}
}

func TestComboValidator_Validate(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		prepare func() PackageComboStrategy
		types   []string
		wantErr bool
	}{
		{
			name: "valid combo",
			prepare: func() PackageComboStrategy {
				return &DefaultComboStrategy{
					allowedSingle: map[string]bool{"bag": true, "film": true},
					allowedCombos: [][]string{{"bag", "film"}},
				}
			},
			types:   []string{"bag", "film"},
			wantErr: false,
		},
		{
			name: "invalid combo",
			prepare: func() PackageComboStrategy {
				return &DefaultComboStrategy{
					allowedSingle: map[string]bool{"bag": true, "box": true},
					allowedCombos: [][]string{},
				}
			},
			types:   []string{"bag", "box"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			strategy := tt.prepare()
			validator := NewComboValidator(strategy)

			err := validator.Validate(tt.types)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestOrderProcessor_Process(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		prepare  func() *ComboValidator
		weight   float64
		price    float64
		packages []string
		want     *Order
		wantErr  bool
	}{
		{
			name: "no packages",
			prepare: func() *ComboValidator {
				return NewComboValidator(NewDefaultComboStrategy())
			},
			weight:   10,
			price:    100,
			packages: []string{},
			want: &Order{
				Weight: 10,
				Price:  100,
			},
			wantErr: false,
		},
		{
			name: "single bag package",
			prepare: func() *ComboValidator {
				return NewComboValidator(NewDefaultComboStrategy())
			},
			weight:   5,
			price:    100,
			packages: []string{"bag"},
			want: &Order{
				Weight: 5,
				Price:  105,
			},
			wantErr: false,
		},
		{
			name: "bag and film combo",
			prepare: func() *ComboValidator {
				return NewComboValidator(NewDefaultComboStrategy())
			},
			weight:   5,
			price:    100,
			packages: []string{"bag", "film"},
			want: &Order{
				Weight: 5,
				Price:  106,
			},
			wantErr: false,
		},
		{
			name: "invalid combo",
			prepare: func() *ComboValidator {
				return NewComboValidator(NewDefaultComboStrategy())
			},
			weight:   5,
			price:    100,
			packages: []string{"bag", "box"},
			want:     nil,
			wantErr:  true,
		},
		{
			name: "heavy order with bag",
			prepare: func() *ComboValidator {
				return NewComboValidator(NewDefaultComboStrategy())
			},
			weight:   15,
			price:    100,
			packages: []string{"bag"},
			want:     nil,
			wantErr:  true,
		},
		{
			name: "invalid package type",
			prepare: func() *ComboValidator {
				return NewComboValidator(NewDefaultComboStrategy())
			},
			weight:   5,
			price:    100,
			packages: []string{"invalid"},
			want:     nil,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			comboValidator := tt.prepare()
			processor := NewOrderProcessor(comboValidator)

			got, err := processor.Process(tt.weight, tt.price, tt.packages)
			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)
			} else {
				assert.NoError(t, err)
				require.NotNil(t, got)
				assert.Equal(t, tt.want.Weight, got.Weight)
				assert.Equal(t, tt.want.Price, got.Price)
			}
		})
	}
}

func TestPackage_GetType(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		pkg  Package
		want string
	}{
		{
			name: "bag type",
			pkg:  &Bag{},
			want: "bag",
		},
		{
			name: "box type",
			pkg:  &Box{},
			want: "box",
		},
		{
			name: "film type",
			pkg:  &Film{},
			want: "film",
		},
		{
			name: "empty type",
			pkg:  &EmptyPackage{},
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			result := tt.pkg.GetType()
			assert.Equal(t, tt.want, result)
		})
	}
}
