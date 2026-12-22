package stringcheck

import (
	"errors"

	validate "github.com/Xwudao/go-validate"
)

func isbn10(s string) bool {
	if len(s) != 10 {
		return false
	}
	sum := 0
	for i := 0; i < 9; i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
		sum += (i + 1) * int(s[i]-'0')
	}
	last := 0
	switch {
	case s[9] == 'X':
		last = 10
	case s[9] >= '0' && s[9] <= '9':
		last = int(s[9] - '0')
	default:
		return false
	}
	return (sum+10*last)%11 == 0
}

func isbnRule(value string) error {
	if !isbn10(value) {
		return errors.New("invalid ISBN-10")
	}
	return nil
}

func newFlatSpec(v Flat) validate.Spec {
	return validate.Spec{
		validate.String("Id", v.Id, validate.NonEmpty(), validate.Custom(validate.UUID())),
		validate.String("Name", v.Name, validate.NonEmpty()),
		validate.String("Email", v.Email, validate.EmailFormat()),
		validate.Int("Age", v.Age, validate.MinValue(18), validate.MaxValue(100)),
		validate.String("Isbn", v.Isbn, validate.NonEmpty(), validate.Custom(isbnRule)),
		validate.String("Address", v.Address, validate.NonEmpty()),
		validate.String("City", v.City, validate.Enum("New York", "Los Angeles", "Chicago", "Houston", "Phoenix")),
		validate.String("State", v.State, validate.NonEmpty()),
		validate.String("ZipCode", v.ZipCode, validate.NonEmpty()),
		validate.String("Country", v.Country, validate.NonEmpty()),
		validate.String("Website", v.Website, validate.NonEmpty(), validate.Custom(validate.URL())),
		validate.String("CreatedAt", v.CreatedAt, validate.NonEmpty()),
	}
}
