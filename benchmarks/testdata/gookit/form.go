package stringcheck

import "github.com/gookit/validate"

var validCities = []string{"New York", "Los Angeles", "Chicago", "Houston", "Phoenix"}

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

func flatOK(v *Input) bool {
	f := &v.Flat
	return structOK(f, func(c *validate.Validation) {
		c.AddRule("Id", "required")
		c.AddRule("Id", "uuid4")
		c.AddRule("Name", "required")
		c.AddRule("Email", "required")
		c.AddRule("Email", "email")
		c.AddRule("Age", "min", 18)
		c.AddRule("Age", "max", 100)
		c.AddRule("Isbn", "required")
		c.AddRule("Address", "required")
		c.AddRule("City", "required")
		c.AddRule("City", "enum", validCities)
		c.AddRule("State", "required")
		c.AddRule("ZipCode", "required")
		c.AddRule("Country", "required")
		c.AddRule("Website", "required")
		c.AddRule("Website", "fullURL")
		c.AddRule("CreatedAt", "required")
	}) && isbn10(f.Isbn)
}
