package pdf

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

// TestDrawSenderBlock_LogoTallerThanText checks that the block ends below the
// logo when the company has few text lines. Otherwise the line under the block
// cuts through the logo.
func TestDrawSenderBlock_LogoTallerThanText(t *testing.T) {
	logo := filepath.Join(t.TempDir(), "logo.png")
	f, err := os.Create(logo)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, image.NewRGBA(image.Rect(0, 0, 8, 8))); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	inv := baseInvoice(t)
	inv.Seller.AddressLines = []string{"One short line"}
	inv.Seller.Phone, inv.Seller.Email = "", ""

	const y0 = 23.0
	blockBottom := func(logoPath string) float64 {
		d := newDoc()
		d.pdf.AddPage()
		inv.Seller.LogoPath = logoPath
		return d.drawSenderBlock(inv, y0)
	}
	if got, min := blockBottom(logo), y0+senderLogoSize; got < min {
		t.Errorf("block ends at %.1fmm, above the bottom of the logo at %.1fmm", got, min)
	}
	// Without a logo, the block must stay as short as its text.
	if got := blockBottom(""); got >= y0+senderLogoSize {
		t.Errorf("block without a logo ends at %.1fmm, want only the text height", got)
	}
}
