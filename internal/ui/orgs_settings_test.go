package ui

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"dock-invoice/internal/model"
	"dock-invoice/internal/org"
)

const leakMarker = "FIRST"

// fillSettings puts leakMarker in every string field of v. It uses reflection
// so that the test also covers fields that are added later.
func fillSettings(v reflect.Value, name string) {
	switch v.Kind() {
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			fillSettings(v.Field(i), name+"."+v.Type().Field(i).Name)
		}
	case reflect.String:
		v.SetString(leakMarker + name)
	case reflect.Slice:
		v.Set(reflect.ValueOf([]string{leakMarker + name}))
	case reflect.Map:
		for _, k := range v.MapKeys() {
			v.SetMapIndex(k, reflect.ValueOf(leakMarker+name))
		}
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Int, reflect.Int32:
		v.SetInt(7)
	}
}

// TestSwitchOrg_NoSettingsFieldLeaks checks every settings field, in memory
// and on the installed Settings tab, after a switch and after a switch back.
func TestSwitchOrg_NoSettingsFieldLeaks(t *testing.T) {
	a, reg := newMultiOrgTestApp(t)
	first, second := reg.List()[0], reg.List()[1]

	s := cloneSettings(a.settings)
	fillSettings(reflect.ValueOf(&s).Elem(), "")
	s.LayoutStyle = model.LayoutClassic
	s.Defaults.CopyType = "DUPLICATE"
	if err := a.saveSettings(s); err != nil {
		t.Fatalf("saveSettings: %v", err)
	}

	if err := a.switchOrg(second.ID); err != nil {
		t.Fatalf("switchOrg: %v", err)
	}
	if want := defaultSettings(); !reflect.DeepEqual(a.settings, want) {
		t.Errorf("second organization settings = %+v, want the defaults %+v", a.settings, want)
	}
	walk(a.settingsTab.Content, func(o any) {
		switch w := o.(type) {
		case *widget.Entry:
			if strings.Contains(w.Text, leakMarker) {
				t.Errorf("Settings entry shows %q from the first organization", w.Text)
			}
		case *widget.Label:
			if strings.Contains(w.Text, leakMarker) {
				t.Errorf("Settings label shows %q from the first organization", w.Text)
			}
		case *widget.Check:
			if w.Checked {
				t.Errorf("check %q kept its value from the first organization", w.Text)
			}
		case *widget.Select:
			if w.Selected == "DUPLICATE" || w.Selected == model.LayoutStyleLabel(model.LayoutClassic) {
				t.Errorf("select kept %q from the first organization", w.Selected)
			}
		}
	})

	if err := a.switchOrg(first.ID); err != nil {
		t.Fatalf("switchOrg back: %v", err)
	}
	if !reflect.DeepEqual(a.settings, s) {
		t.Errorf("first organization settings = %+v, want %+v", a.settings, s)
	}
}

// TestRenderAndSave_SameNumberInTwoOrgs checks that a company cannot overwrite
// the PDF of another company that uses the same invoice number.
func TestRenderAndSave_SameNumberInTwoOrgs(t *testing.T) {
	withRedirectedHome(t)
	a, reg := newMultiOrgTestApp(t)
	inv := model.Invoice{Type: model.InvoiceDomestic, Number: "INV-1", Date: time.Now(), Currency: "INR"}

	firstPath, err := a.renderAndSave(inv)
	if err != nil {
		t.Fatalf("renderAndSave (first): %v", err)
	}
	before, err := os.ReadFile(firstPath)
	if err != nil {
		t.Fatal(err)
	}

	if err := a.switchOrg(reg.List()[1].ID); err != nil {
		t.Fatalf("switchOrg: %v", err)
	}
	a.settings.Company.Name = "Second Business Inc"
	secondPath, err := a.renderAndSave(inv)
	if err != nil {
		t.Fatalf("renderAndSave (second): %v", err)
	}
	if firstPath == secondPath {
		t.Errorf("both organizations write to %s", firstPath)
	}
	after, err := os.ReadFile(firstPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Error("the second organization overwrote the PDF of the first")
	}
}

// TestDefaultOutputDir_LegacyOrgKeepsTopFolder checks that an upgraded install
// continues to write PDFs where its existing files are.
func TestDefaultOutputDir_LegacyOrgKeepsTopFolder(t *testing.T) {
	home := withRedirectedHome(t)
	reg, err := org.Load(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := reg.AdoptLegacy("Old Business", LegacyDBFileName); err != nil {
		t.Fatal(err)
	}
	got, err := (&App{orgs: reg}).defaultOutputDir()
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(home, "Documents", "Invoices"); got != want {
		t.Errorf("defaultOutputDir = %q, want %q", got, want)
	}
}

// TestManageOrgsDialog_AddAndOpenClosesDialog checks that the dialog does not
// stay on screen with the previous organization marked as open.
func TestManageOrgsDialog_AddAndOpenClosesDialog(t *testing.T) {
	a, _ := newMultiOrgTestApp(t)
	test.Tap(orgsButton(a))

	entry := findEntryByPlaceholder(t, a.win.Canvas().Overlays().Top(), "New organization name")
	entry.SetText("Third Business")
	entry.OnSubmitted(entry.Text)
	yes := buttonsByText(a.win.Canvas().Overlays().Top(), "Yes")
	if len(yes) != 1 {
		t.Fatalf("found %d Yes buttons, want 1", len(yes))
	}
	test.Tap(yes[0])

	if o, _ := a.orgs.Active(); o.Name != "Third Business" {
		t.Errorf("active organization = %q, want Third Business", o.Name)
	}
	if a.win.Canvas().Overlays().Top() != nil {
		t.Error("the Organizations dialog is still open after the switch")
	}
}

// TestSettingsScreen_RemoveLogoAndSignature checks that Remove, then Save,
// leaves no path for the PDF to fall back to.
func TestSettingsScreen_RemoveLogoAndSignature(t *testing.T) {
	a := newTestApp(t)
	s := cloneSettings(a.settings)
	s.LogoPath, s.Company.LogoPath = "/tmp/logo.png", "/tmp/logo.png"
	s.SignaturePath, s.Company.SignaturePath = "/tmp/sig.png", "/tmp/sig.png"
	if err := a.saveSettings(s); err != nil {
		t.Fatalf("saveSettings: %v", err)
	}

	screen := a.buildSettingsContainer()
	remove := buttonsByText(screen, "Remove")
	if len(remove) != 2 {
		t.Fatalf("found %d Remove buttons, want 2", len(remove))
	}
	for _, b := range remove {
		test.Tap(b)
	}
	if got := sellerFromSettings(a.settings).LogoPath; got != "/tmp/logo.png" {
		t.Errorf("Remove took effect before Save: logo = %q", got)
	}
	test.Tap(buttonsByText(screen, "Save settings")[0])

	got, ok, err := a.db.GetSettings()
	if err != nil || !ok {
		t.Fatalf("GetSettings: ok=%v err=%v", ok, err)
	}
	if c := sellerFromSettings(got); c.LogoPath != "" || c.SignaturePath != "" {
		t.Errorf("saved logo = %q, signature = %q, want both empty", c.LogoPath, c.SignaturePath)
	}
}
