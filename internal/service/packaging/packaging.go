package packaging

import (
	"slices"

	cstmErr "gitlab.ozon.dev/r_lion_martinov/homework/pkg/custom_errors"
)

type Package interface {
	Apply(order *Order) error
	GetType() string
}

type Order struct {
	Weight float64
	Price  float64
}

type Bag struct{}

func (b *Bag) Apply(order *Order) error {
	if order.Weight >= 10 {
		return cstmErr.ErrWeightTooHeavy
	}
	order.Price += 5
	return nil
}
func (b *Bag) GetType() string { return "bag" }

type Box struct{}

func (b *Box) Apply(order *Order) error {
	if order.Weight >= 30 {
		return cstmErr.ErrWeightTooHeavy
	}
	order.Price += 20
	return nil
}
func (b *Box) GetType() string { return "box" }

type Film struct{}

func (f *Film) Apply(order *Order) error {
	order.Price += 1
	return nil
}
func (f *Film) GetType() string { return "film" }

type EmptyPackage struct{}

func (e *EmptyPackage) Apply(order *Order) error {
	return nil
}
func (e *EmptyPackage) GetType() string { return "" }

func PackageFactory(packageType string) (Package, error) {
	switch packageType {
	case "":
		return &EmptyPackage{}, nil
	case "bag":
		return &Bag{}, nil
	case "box":
		return &Box{}, nil
	case "film":
		return &Film{}, nil
	default:
		return nil, cstmErr.ErrInvalidPackage
	}
}

type PackageComboStrategy interface {
	IsValidCombo(types []string) bool
}

type DefaultComboStrategy struct {
	allowedSingle map[string]bool
	allowedCombos [][]string
}

func NewDefaultComboStrategy() *DefaultComboStrategy {
	return &DefaultComboStrategy{
		allowedSingle: map[string]bool{
			"":     true,
			"bag":  true,
			"box":  true,
			"film": true,
		},
		allowedCombos: [][]string{
			{"bag", "film"},
			{"box", "film"},
		},
	}
}

func (s *DefaultComboStrategy) IsValidCombo(types []string) bool {
	if len(types) == 0 {
		return s.allowedSingle[""]
	}

	if len(types) == 1 {
		return s.allowedSingle[types[0]]
	}

	for _, combo := range s.allowedCombos {
		if slices.Equal(types, combo) {
			return true
		}
	}

	return false
}

type ComboValidator struct {
	strategy PackageComboStrategy
}

func NewComboValidator(strategy PackageComboStrategy) *ComboValidator {
	return &ComboValidator{strategy: strategy}
}

func (v *ComboValidator) Validate(types []string) error {
	if !v.strategy.IsValidCombo(types) {
		return cstmErr.ErrInvalidPackage
	}
	return nil
}

type OrderProcessor struct {
	comboValidator *ComboValidator
}

func NewOrderProcessor(validator *ComboValidator) *OrderProcessor {
	return &OrderProcessor{comboValidator: validator}
}

func (p *OrderProcessor) Process(weight, price float64, packages []string) (*Order, error) {
	if err := p.comboValidator.Validate(packages); err != nil {
		return nil, err
	}

	order := &Order{Weight: weight, Price: price}

	if len(packages) == 0 {
		return order, nil
	}

	for _, pkg := range packages {
		packageInstance, err := PackageFactory(pkg)
		if err != nil {
			return nil, err
		}

		if err := packageInstance.Apply(order); err != nil {
			return nil, err
		}
	}

	return order, nil
}
