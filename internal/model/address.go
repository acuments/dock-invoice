package model

import (
	"strings"
	"unicode"
)

// PostalLines returns the full address to print: the address lines, then one
// line with the city, PIN code and state, such as "Chennai 100001, Tamil Nadu".
// It leaves out each part that the address lines already contain, because some
// users also type the city and the PIN code there.
func (c Company) PostalLines() []string {
	city := strings.TrimSpace(c.City)
	pin := strings.TrimSpace(c.Pincode)
	state := strings.TrimSpace(c.StateName)
	if resolved, ok := GSTStateName(state); ok { // the name field holds a code
		state = resolved
	} else if state == "" {
		state, _ = GSTStateName(c.StateCode)
	}

	lines := append([]string(nil), c.AddressLines...)
	var place []string
	if city != "" && !hasPlace(lines, city, state) {
		place = append(place, city)
	}
	if pin != "" && !hasPincode(lines, pin) {
		place = append(place, pin)
	}
	last := strings.Join(place, " ")
	if state != "" && !hasPlace(lines, state, city) && !strings.EqualFold(state, city) {
		if last != "" {
			last += ", "
		}
		last += state
	}
	if last != "" {
		lines = append(lines, last)
	}
	return lines
}

// hasPlace reports whether a line names the place. It compares the full text
// between digits and punctuation, so "Delhi Road" does not count as "Delhi".
// other is the second place name that can stand next to it without a comma.
func hasPlace(lines []string, place, other string) bool {
	for _, line := range lines {
		for _, part := range strings.FieldsFunc(line, func(r rune) bool {
			return !unicode.IsLetter(r) && !unicode.IsMark(r) && !unicode.IsSpace(r)
		}) {
			part = strings.Join(strings.Fields(part), " ")
			if strings.EqualFold(part, place) ||
				strings.EqualFold(part, place+" "+other) ||
				strings.EqualFold(part, other+" "+place) {
				return true
			}
		}
	}
	return false
}

// hasPincode ignores spaces, because "100 001" and "100001" are the same.
func hasPincode(lines []string, pin string) bool {
	pin = strings.ReplaceAll(pin, " ", "")
	for _, line := range lines {
		if strings.Contains(strings.ReplaceAll(line, " ", ""), pin) {
			return true
		}
	}
	return false
}
