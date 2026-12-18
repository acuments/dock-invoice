package model

import (
	"reflect"
	"testing"
)

func TestCompany_PostalLines(t *testing.T) {
	company := func(lines ...string) Company {
		return Company{AddressLines: lines, City: "Chennai", Pincode: "100001", StateCode: "33", StateName: "Tamil Nadu"}
	}
	codeOnly := company("1 Main Road")
	codeOnly.StateName = ""
	codeAsName := company("1 Main Road")
	codeAsName.StateName = "33"
	delhi := Company{AddressLines: []string{"5 Delhi Road"}, City: "Delhi", Pincode: "100001", StateCode: "07", StateName: "Delhi"}

	for _, tc := range []struct {
		name    string
		company Company
		want    []string
	}{
		{"all parts missing", company("1 Main Road"), []string{"1 Main Road", "Chennai 100001, Tamil Nadu"}},
		{"all parts on their own lines", company("1 Main Road", "Chennai 100001", "Tamil Nadu", "India"), []string{"1 Main Road", "Chennai 100001", "Tamil Nadu", "India"}},
		{"all parts on one line", company("1 Main Road, CHENNAI - 100 001, tamil nadu"), []string{"1 Main Road, CHENNAI - 100 001, tamil nadu"}},
		{"city and state without a comma", company("1 Main Road", "Chennai Tamil Nadu"), []string{"1 Main Road", "Chennai Tamil Nadu", "100001"}},
		{"only the city present", company("1 Main Road", "Chennai"), []string{"1 Main Road", "Chennai", "100001, Tamil Nadu"}},
		{"street has the name of the city", delhi, []string{"5 Delhi Road", "Delhi 100001"}},
		{"state from its code", codeOnly, []string{"1 Main Road", "Chennai 100001, Tamil Nadu"}},
		{"state code in the name field", codeAsName, []string{"1 Main Road", "Chennai 100001, Tamil Nadu"}},
		{"nothing configured", Company{}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.company.PostalLines(); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("PostalLines() = %q, want %q", got, tc.want)
			}
		})
	}

	c := company("1 Main Road")
	c.PostalLines()
	if len(c.AddressLines) != 1 {
		t.Error("PostalLines changed the stored address lines")
	}
}
